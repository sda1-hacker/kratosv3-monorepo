package configx

import (
	"context"
	"fmt"
	"log/slog"
	"sync/atomic"

	"github.com/go-kratos/kratos/v3/config"
	"github.com/nacos-group/nacos-sdk-go/v2/clients"
	"github.com/nacos-group/nacos-sdk-go/v2/clients/config_client"
	"github.com/nacos-group/nacos-sdk-go/v2/common/constant"
	"github.com/nacos-group/nacos-sdk-go/v2/vo"
)

type NacosConfigOption struct {
	Addr        string
	Port        uint64
	NamespaceID string // 默认 public 传 ""
	Group       string // 默认 "DEFAULT_GROUP"
	DataID      string // 例如 "bff-dynamic.yaml"
	Format      string // 默认 "yaml"
}

type nacosSource struct {
	client config_client.IConfigClient
	group  string
	dataID string
	format string
}

// NewNacosSource 用 nacos-sdk-go/v2 构造 Kratos config.Source（走 Nacos 2.x gRPC 实时推送）
func NewNacosSource(opt NacosConfigOption, logger *slog.Logger) (config.Source, func(), error) {
	if opt.Group == "" {
		opt.Group = "DEFAULT_GROUP"
	}
	if opt.Format == "" {
		opt.Format = "yaml"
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
	cleanup := func() {
		logger.Info("closing nacos config client", slog.String("data_id", opt.DataID))
		cli.CloseClient()
	}
	return &nacosSource{
		client: cli,
		group:  opt.Group,
		dataID: opt.DataID,
		format: opt.Format,
	}, cleanup, nil
}

// Load 首次拉取配置（实现 config.Source 接口）
func (s *nacosSource) Load() ([]*config.KeyValue, error) {
	content, err := s.client.GetConfig(vo.ConfigParam{
		DataId: s.dataID,
		Group:  s.group,
	})
	if err != nil {
		return nil, err
	}
	return []*config.KeyValue{{
		Key:    s.dataID,
		Value:  []byte(content),
		Format: s.format,
	}}, nil
}

// Watch 监听 Nacos 控制台点击“发布”时的推送事件（实现 config.Source 接口）
func (s *nacosSource) Watch() (config.Watcher, error) {
	ctx, cancel := context.WithCancel(context.Background())
	ch := make(chan string, 1)

	err := s.client.ListenConfig(vo.ConfigParam{
		DataId: s.dataID,
		Group:  s.group,
		OnChange: func(namespace, group, dataId, data string) {
			select {
			case ch <- data:
			default:
				<-ch
				ch <- data
			}
		},
	})
	if err != nil {
		cancel()
		return nil, err
	}
	return &nacosWatcher{
		ctx:    ctx,
		cancel: cancel,
		ch:     ch,
		source: s,
	}, nil
}

type nacosWatcher struct {
	ctx    context.Context
	cancel context.CancelFunc
	ch     chan string
	source *nacosSource
}

func (w *nacosWatcher) Next() ([]*config.KeyValue, error) {
	select {
	case <-w.ctx.Done():
		return nil, w.ctx.Err()
	case content := <-w.ch:
		return []*config.KeyValue{{
			Key:    w.source.dataID,
			Value:  []byte(content),
			Format: w.source.format,
		}}, nil
	}
}

func (w *nacosWatcher) Stop() error {
	w.cancel()
	return w.source.client.CancelListenConfig(vo.ConfigParam{
		DataId: w.source.dataID,
		Group:  w.source.group,
	})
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
