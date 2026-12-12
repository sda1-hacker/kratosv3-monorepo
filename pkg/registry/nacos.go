package registry

import (
	"fmt"
	"github.com/go-kratos/kratos/v3/selector"
	"github.com/go-kratos/kratos/v3/selector/p2c"
	"log/slog"

	nacosregistry "github.com/go-kratos/kratos/contrib/registry/nacos/v3"
	kregistry "github.com/go-kratos/kratos/v3/registry"
	"github.com/nacos-group/nacos-sdk-go/v2/clients"
	"github.com/nacos-group/nacos-sdk-go/v2/common/constant"
	"github.com/nacos-group/nacos-sdk-go/v2/vo"
)

// NacosConfig 连接 Nacos 所需的基础参数
type NacosConfig struct {
	Addr        string
	Port        uint64
	NamespaceID string // ⚠️ Nacos 坑点：默认 public 命名空间必须传空字符串 ""，不要传 "public"！
}

func init() {
	// 统一配置全局 gRPC 客户端负载均衡策略：
	// • p2c.NewBuilder()：二选一最小负载（生产高并发最推荐）
	// • wrr.NewBuilder()：加权轮询（本地双实例测试交替打日志最直观）
	selector.SetGlobalSelector(p2c.NewBuilder())
}

func newNacosRegistry(cfg NacosConfig, logger *slog.Logger) (*nacosregistry.Registry, func(), error) {
	sc := []constant.ServerConfig{
		*constant.NewServerConfig(cfg.Addr, cfg.Port),
	}
	cc := &constant.ClientConfig{
		NamespaceId:         cfg.NamespaceID,
		TimeoutMs:           5000,
		NotLoadCacheAtStart: true,
		LogDir:              "/tmp/nacos/log",   // 放 /tmp，防止污染项目仓库目录
		CacheDir:            "/tmp/nacos/cache", // 同上
		LogLevel:            "warn",
	}

	cli, err := clients.NewNamingClient(vo.NacosClientParam{
		ClientConfig:  cc,
		ServerConfigs: sc,
	})
	if err != nil {
		return nil, nil, fmt.Errorf("connect nacos naming failed: %w", err)
	}

	cleanup := func() {
		logger.Info("closing nacos naming client")
		cli.CloseClient()
	}
	return nacosregistry.New(cli), cleanup, nil
}

// NewNacosRegistrar 给服务端（如 app/iam）用，实现 kregistry.Registrar
func NewNacosRegistrar(cfg NacosConfig, logger *slog.Logger) (kregistry.Registrar, func(), error) {
	return newNacosRegistry(cfg, logger)
}

// NewNacosDiscovery 给调用方（如 app/bff）用，实现 kregistry.Discovery
func NewNacosDiscovery(cfg NacosConfig, logger *slog.Logger) (kregistry.Discovery, func(), error) {
	return newNacosRegistry(cfg, logger)
}
