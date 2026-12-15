package data

import (
	"context"
	"database/sql"
	"fmt"
	"log/slog"
	"time"

	"kratosv3-monorepo/app/iam/internal/conf"
	"kratosv3-monorepo/app/iam/internal/data/ent"

	entsql "entgo.io/ent/dialect/sql"
	_ "github.com/go-sql-driver/mysql"
	"github.com/google/wire"
	"github.com/redis/go-redis/v9"
)

// ProviderSet 提供 IAM 数据层依赖（数据源句柄、健康就绪探针、仓储实现）
var ProviderSet = wire.NewSet(NewData, NewHealthChecker, NewIamRepo)

// HealthChecker K8s 就绪探针函数类型（/readyz 调用，实时探测 MySQL 与 Redis 连通性）
type HealthChecker func(context.Context) error

// Data 封装 IAM 服务的数据源句柄（MySQL Ent 客户端与 Redis 缓存客户端）
type Data struct {
	sqlDB    *sql.DB       // 底层原生 sql.DB，用于连接池管理与 /readyz 实时探活
	db       *ent.Client   // Ent ORM 客户端（底层已挂载连接池配置）
	rdb      *redis.Client // Redis 客户端（用于 TokenVersion 秒踢与角色权限 Cache-Aside 缓存）
	cacheTTL time.Duration // Redis 权限缓存统一过期时间（来自 config.yaml data.redis.cache_ttl）
	log      *slog.Logger  // 结构化日志句柄
}

// NewHealthChecker 返回用于 /readyz 端点的真实依赖就绪检测函数
func NewHealthChecker(d *Data) HealthChecker {
	return func(ctx context.Context) error {
		if err := d.sqlDB.PingContext(ctx); err != nil {
			return fmt.Errorf("mysql not ready: %w", err)
		}
		if err := d.rdb.Ping(ctx).Err(); err != nil {
			return fmt.Errorf("redis not ready: %w", err)
		}
		return nil
	}
}

// NewData 初始化 MySQL 与 Redis 连接（遵循生产规范：不在业务进程启动期执行 DDL 或 Seed，
// 建表与基础数据初始化统一由 deploy/sql/001_iam_schema.sql & 002_iam_seed.sql 管理）
func NewData(c *conf.Data, logger *slog.Logger) (*Data, func(), error) {
	// 1. 初始化 MySQL (Ent + 生产级连接池配置)
	dc := c.GetDatabase()
	drv, err := entsql.Open(dc.GetDriver(), dc.GetSource())
	if err != nil {
		return nil, nil, fmt.Errorf("open mysql failed: %w", err)
	}
	sqlDB := drv.DB()
	if maxIdle := int(dc.GetMaxIdleConns()); maxIdle > 0 {
		sqlDB.SetMaxIdleConns(maxIdle)
	}
	if maxOpen := int(dc.GetMaxOpenConns()); maxOpen > 0 {
		sqlDB.SetMaxOpenConns(maxOpen)
	}
	if maxLife := dc.GetConnMaxLifetime().AsDuration(); maxLife > 0 {
		sqlDB.SetConnMaxLifetime(maxLife)
	}

	initCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := sqlDB.PingContext(initCtx); err != nil {
		_ = drv.Close()
		return nil, nil, fmt.Errorf("ping mysql failed: %w", err)
	}

	db := ent.NewClient(ent.Driver(drv))
	if dc.GetDebug() {
		db = db.Debug()
	}

	// 2. 初始化 Redis（支持密码、DB 索引、自定义缓存 TTL）
	rc := c.GetRedis()
	rdb := redis.NewClient(&redis.Options{
		Addr:         rc.GetAddr(),
		Password:     rc.GetPassword(),
		DB:           int(rc.GetDb()),
		ReadTimeout:  rc.GetReadTimeout().AsDuration(),
		WriteTimeout: rc.GetWriteTimeout().AsDuration(),
	})
	if err := rdb.Ping(initCtx).Err(); err != nil {
		_ = db.Close()
		return nil, nil, fmt.Errorf("connect redis failed: %w", err)
	}

	cacheTTL := rc.GetCacheTtl().AsDuration()
	if cacheTTL <= 0 {
		cacheTTL = 30 * time.Minute
	}

	cleanup := func() {
		logger.Info("closing iam data resources (mysql & redis)")
		if err := rdb.Close(); err != nil {
			logger.Error("failed closing redis", slog.Any("err", err))
		}
		if err := db.Close(); err != nil {
			logger.Error("failed closing mysql", slog.Any("err", err))
		}
	}

	return &Data{
		sqlDB:    sqlDB,
		db:       db,
		rdb:      rdb,
		cacheTTL: cacheTTL,
		log:      logger,
	}, cleanup, nil
}
