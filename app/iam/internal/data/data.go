package data

import (
	"context"
	"fmt"
	"github.com/redis/go-redis/v9"
	"log/slog"

	"kratosv3-monorepo/app/iam/internal/conf"
	"kratosv3-monorepo/app/iam/internal/data/ent"

	_ "github.com/go-sql-driver/mysql"
	"github.com/google/wire"
)

var ProviderSet = wire.NewSet(NewData, NewIamRepo)

type Data struct {
	db  *ent.Client
	rdb *redis.Client
	log *slog.Logger
}

func NewData(c *conf.Data, logger *slog.Logger) (*Data, func(), error) {
	// 1. 初始化 MySQL (Ent)
	dc := c.GetDatabase()
	db, err := ent.Open(dc.GetDriver(), dc.GetSource())
	if err != nil {
		return nil, nil, fmt.Errorf("open mysql failed: %w", err)
	}
	if dc.GetDebug() {
		db = db.Debug()
	}
	if dc.GetAutoMigrate() {
		if err := db.Schema.Create(context.Background()); err != nil {
			_ = db.Close()
			return nil, nil, fmt.Errorf("auto migrate failed: %w", err)
		}
	}

	// 2. 初始化 Redis
	rc := c.GetRedis()
	rdb := redis.NewClient(&redis.Options{
		Addr:         rc.GetAddr(),
		ReadTimeout:  rc.GetReadTimeout().AsDuration(),
		WriteTimeout: rc.GetWriteTimeout().AsDuration(),
	})
	if err := rdb.Ping(context.Background()).Err(); err != nil {
		_ = db.Close()
		return nil, nil, fmt.Errorf("connect redis failed: %w", err)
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

	return &Data{db: db, rdb: rdb, log: logger}, cleanup, nil
}
