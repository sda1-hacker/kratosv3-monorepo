package configx

import (
	"fmt"
	"log/slog"
	"sync/atomic"

	nacosconfig "github.com/go-kratos/kratos/contrib/config/nacos/v3"
	"github.com/go-kratos/kratos/v3/config"
	"github.com/nacos-group/nacos-sdk-go/clients"
	"github.com/nacos-group/nacos-sdk-go/common/constant"
	"github.com/nacos-group/nacos-sdk-go/vo"
)

type NacosConfigOption struct {
	Addr        string
	Port        uint64
	NamespaceID string // 默认 public 留空 ""
	Group       string // 默认 "DEFAULT_GROUP"
	DataID      string // 例如 "bff-dynamic.yaml"（必须带 .yaml 后缀，官方插件靠后缀识别格式！）
}

// NewNacosSource 直接使用 Kratos 官方 contrib/config/nacos/v3 插件
func NewNacosSource(opt NacosConfigOption, logger *slog.Logger) (config.Source, func(), error) {
	if opt.Group == "" {
		opt.Group = "DEFAULT_GROUP"
	}
	sc := []constant.ServerConfig{
		*constant.NewServerConfig(opt.Addr, opt.Port),
	}
	cc := &constant.ClientConfig{
		NamespaceId:         opt.NamespaceID,
		TimeoutMs:           5000,
		NotLoadCacheAtStart: true,
		LogDir:              "/tmp/nacos/log",
		CacheDir:            "/tmp/nacos/cache",
		LogLevel:            "warn",
	}

	cli, err := clients.NewConfigClient(vo.NacosClientParam{
		ClientConfig:  cc,
		ServerConfigs: sc,
	})
	if err != nil {
		return nil, nil, fmt.Errorf("connect nacos config failed: %w", err)
	}

	src := nacosconfig.NewConfigSource(
		cli,
		nacosconfig.WithDataID(opt.DataID),
		nacosconfig.WithGroup(opt.Group),
	)
	cleanup := func() {
		logger.Info("closing nacos config client", slog.String("data_id", opt.DataID))
	}
	return src, cleanup, nil
}

// DynamicHolder 基于 atomic.Pointer 的无锁热更新配置容器（100% 并发安全）
type DynamicHolder[T any] struct {
	val atomic.Pointer[T]
}

func NewDynamicHolder[T any](c config.Config, key string, defaultVal T, logger *slog.Logger) (*DynamicHolder[T], error) {
	h := &DynamicHolder[T]{}
	initVal := defaultVal
	if err := c.Value(key).Scan(&initVal); err != nil {
		logger.Warn("scan initial dynamic config failed, using default", slog.String("key", key), slog.Any("err", err))
	}
	h.val.Store(&initVal)

	if err := c.Watch(key, func(k string, v config.Value) {
		next := defaultVal
		if err := v.Scan(&next); err != nil {
			logger.Error("reload dynamic config failed", slog.String("key", k), slog.Any("err", err))
			return
		}
		h.val.Store(&next)
		logger.Info("nacos dynamic config hot-reloaded!", slog.String("key", k), slog.Any("value", next))
	}); err != nil {
		return nil, err
	}

	return h, nil
}

func (h *DynamicHolder[T]) Get() T {
	return *h.val.Load()
}
