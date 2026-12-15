package registry

import (
	"fmt"
	"log/slog"

	nacosregistry "github.com/go-kratos/kratos/contrib/registry/nacos/v3"
	kregistry "github.com/go-kratos/kratos/v3/registry"
	"github.com/go-kratos/kratos/v3/selector"
	"github.com/go-kratos/kratos/v3/selector/p2c"
	"github.com/nacos-group/nacos-sdk-go/v2/clients"
	"github.com/nacos-group/nacos-sdk-go/v2/common/constant"
	"github.com/nacos-group/nacos-sdk-go/v2/vo"
)

// NacosConfig 连接 Nacos 注册中心所需参数（全部由配置文件传入，零硬编码）
type NacosConfig struct {
	Addr        string // Nacos 服务地址
	Port        uint64 // Nacos 端口（默认 8848，gRPC 端口自动为 Port+1000）
	NamespaceID string // 命名空间 ID（默认 public 传 ""，本项目使用 "kratos"）
	Group       string // 服务注册分组名（默认 DEFAULT_GROUP）
	TimeoutMs   uint64 // 客户端请求超时时间（毫秒，默认 5000）
	LogDir      string // Nacos SDK 本地日志目录（默认 /tmp/nacos/log）
	CacheDir    string // Nacos SDK 本地服务列表容灾缓存目录（默认 /tmp/nacos/cache）
	LogLevel    string // Nacos SDK 自身日志级别（默认 warn）
}

func init() {
	// 全局 gRPC 客户端负载均衡默认策略：P2C（二选一最小负载）
	selector.SetGlobalSelector(p2c.NewBuilder())
}

func (c *NacosConfig) withDefaults() NacosConfig {
	out := *c
	if out.TimeoutMs == 0 {
		out.TimeoutMs = 5000
	}
	if out.LogDir == "" {
		out.LogDir = "/tmp/nacos/log"
	}
	if out.CacheDir == "" {
		out.CacheDir = "/tmp/nacos/cache"
	}
	if out.LogLevel == "" {
		out.LogLevel = "warn"
	}
	return out
}

func newNacosRegistry(cfg NacosConfig, logger *slog.Logger) (*nacosregistry.Registry, func(), error) {
	cfg = cfg.withDefaults()
	sc := []constant.ServerConfig{
		*constant.NewServerConfig(cfg.Addr, cfg.Port),
	}
	cc := &constant.ClientConfig{
		NamespaceId:         cfg.NamespaceID,
		TimeoutMs:           cfg.TimeoutMs,
		NotLoadCacheAtStart: true,
		LogDir:              cfg.LogDir,
		CacheDir:            cfg.CacheDir,
		LogLevel:            cfg.LogLevel,
	}

	cli, err := clients.NewNamingClient(vo.NacosClientParam{
		ClientConfig:  cc,
		ServerConfigs: sc,
	})
	if err != nil {
		return nil, nil, fmt.Errorf("connect nacos naming failed: %w", err)
	}

	var opts []nacosregistry.Option
	if cfg.Group != "" {
		opts = append(opts, nacosregistry.WithGroup(cfg.Group))
	}

	cleanup := func() {
		logger.Info("closing nacos naming client")
		cli.CloseClient()
	}
	return nacosregistry.New(cli, opts...), cleanup, nil
}

// NewNacosRegistrar 给服务端（如 app/iam）用，实现 kregistry.Registrar
func NewNacosRegistrar(cfg NacosConfig, logger *slog.Logger) (kregistry.Registrar, func(), error) {
	return newNacosRegistry(cfg, logger)
}

// NewNacosDiscovery 给调用方（如 app/bff）用，实现 kregistry.Discovery
func NewNacosDiscovery(cfg NacosConfig, logger *slog.Logger) (kregistry.Discovery, func(), error) {
	return newNacosRegistry(cfg, logger)
}
