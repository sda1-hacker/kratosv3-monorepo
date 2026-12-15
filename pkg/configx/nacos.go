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

// NacosConfigOption 连接 Nacos 配置中心的参数（全部来自本地 Bootstrap YAML，零硬编码）
type NacosConfigOption struct {
	Addr        string // Nacos 服务地址（如 127.0.0.1）
	Port        uint64 // Nacos HTTP 端口（默认 8848）
	NamespaceID string // 命名空间 ID（默认 public 留空 ""，本项目使用 "kratos"）
	Group       string // 配置分组名（默认 "DEFAULT_GROUP"）
	DataID      string // 配置文件 Data ID（如 "bff-dynamic.yaml"，必须带 .yaml 后缀以便 Kratos 解码）
	TimeoutMs   uint64 // 请求 Nacos 超时时间（毫秒，默认 5000）
	LogDir      string // Nacos SDK 本地日志目录（默认 /tmp/nacos/log）
	CacheDir    string // Nacos SDK 本地容灾缓存目录（默认 /tmp/nacos/cache）
	LogLevel    string // Nacos SDK 自身日志级别（默认 warn）
}

// NewNacosSource 使用 Kratos 官方 contrib/config/nacos/v3 插件
func NewNacosSource(opt NacosConfigOption, logger *slog.Logger) (config.Source, func(), error) {
	if opt.Group == "" {
		opt.Group = "DEFAULT_GROUP"
	}
	if opt.TimeoutMs == 0 {
		opt.TimeoutMs = 5000
	}
	if opt.LogDir == "" {
		opt.LogDir = "/tmp/nacos/log"
	}
	if opt.CacheDir == "" {
		opt.CacheDir = "/tmp/nacos/cache"
	}
	if opt.LogLevel == "" {
		opt.LogLevel = "warn"
	}

	sc := []constant.ServerConfig{
		*constant.NewServerConfig(opt.Addr, opt.Port),
	}
	cc := &constant.ClientConfig{
		NamespaceId:         opt.NamespaceID,
		TimeoutMs:           opt.TimeoutMs,
		NotLoadCacheAtStart: true,
		LogDir:              opt.LogDir,
		CacheDir:            opt.CacheDir,
		LogLevel:            opt.LogLevel,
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
		logger.Info("closing nacos config source", slog.String("data_id", opt.DataID))
	}
	return src, cleanup, nil
}

// DynamicHolder 基于 atomic.Pointer 的无锁热更新配置容器（100% 并发安全）
type DynamicHolder[T any] struct {
	val      atomic.Pointer[T]
	onChange func(T)
}

// NewDynamicHolder 首次加载并开启 Watch；可选传入 onChange 钩子（如联动热改日志级别、热改限流QPS）
func NewDynamicHolder[T any](
	c config.Config,
	key string,
	defaultVal T,
	logger *slog.Logger,
	onChange ...func(T),
) (*DynamicHolder[T], error) {
	h := &DynamicHolder[T]{}
	if len(onChange) > 0 {
		h.onChange = onChange[0]
	}

	initVal := defaultVal
	if err := c.Value(key).Scan(&initVal); err != nil {
		logger.Warn("scan initial dynamic config failed, using default", slog.String("key", key), slog.Any("err", err))
	}
	h.val.Store(&initVal)
	if h.onChange != nil {
		h.onChange(initVal)
	}

	if err := c.Watch(key, func(k string, v config.Value) {
		next := defaultVal
		if err := v.Scan(&next); err != nil {
			logger.Error("reload dynamic config failed", slog.String("key", k), slog.Any("err", err))
			return
		}
		h.val.Store(&next)
		if h.onChange != nil {
			h.onChange(next)
		}
		logger.Info("nacos dynamic config hot-reloaded!", slog.String("key", k), slog.Any("value", next))
	}); err != nil {
		return nil, err
	}

	return h, nil
}

func (h *DynamicHolder[T]) Get() T {
	return *h.val.Load()
}
