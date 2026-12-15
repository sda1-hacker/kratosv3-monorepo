package data

import (
	"context"
	"database/sql"
	"fmt"
	"log/slog"
	"time"

	"kratosv3-monorepo/app/todo/internal/conf"
	"kratosv3-monorepo/app/todo/internal/data/ent"

	entsql "entgo.io/ent/dialect/sql"
	_ "github.com/go-sql-driver/mysql"
	"github.com/google/wire"
)

// ProviderSet 提供 Todo 数据层依赖（数据源句柄、/readyz 探针、仓储实现）
var ProviderSet = wire.NewSet(NewData, NewHealthChecker, NewTodoRepo)

// HealthChecker K8s 就绪探针函数（/readyz 调用，实时探测 MySQL 连通性）
type HealthChecker func(context.Context) error

// Data 封装 Todo 服务的数据源句柄
type Data struct {
	sqlDB *sql.DB      // 底层原生 sql.DB，用于连接池管理与 /readyz 探活
	db    *ent.Client  // Ent ORM 客户端
	log   *slog.Logger // 结构化日志句柄
}

// NewHealthChecker 返回用于 /readyz 端点的真实数据库探活函数
func NewHealthChecker(d *Data) HealthChecker {
	return func(ctx context.Context) error {
		if err := d.sqlDB.PingContext(ctx); err != nil {
			return fmt.Errorf("mysql not ready: %w", err)
		}
		return nil
	}
}

// NewData 初始化 MySQL 连接池（严格遵循生产规范：不执行运行期 DDL，建表由 deploy/sql/ 管理）
func NewData(c *conf.Data, logger *slog.Logger) (*Data, func(), error) {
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

	cleanup := func() {
		logger.Info("closing todo data resources (mysql)")
		if err := db.Close(); err != nil {
			logger.Error("failed closing mysql", slog.Any("err", err))
		}
	}

	return &Data{sqlDB: sqlDB, db: db, log: logger}, cleanup, nil
}
