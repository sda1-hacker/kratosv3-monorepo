package data

import (
	"context"
	"log/slog"

	iamv1 "kratosv3-monorepo/api/iam/v1"
	"kratosv3-monorepo/app/bff/internal/conf"
	pkgreg "kratosv3-monorepo/pkg/registry"

	kregistry "github.com/go-kratos/kratos/v3/registry"
	"github.com/google/wire"
)

// 数据源来自于外部的 rpc 服务，所以定义到 data 层

var ProviderSet = wire.NewSet(NewDiscovery, NewIamClient)

func NewDiscovery(c *conf.Registry, logger *slog.Logger) (kregistry.Discovery, func(), error) {
	nc := c.GetNacos()
	return pkgreg.NewNacosDiscovery(pkgreg.NacosConfig{
		Addr:        nc.GetAddr(),
		Port:        nc.GetPort(),
		NamespaceID: nc.GetNamespaceId(),
	}, logger)
}

func NewIamClient(d kregistry.Discovery, logger *slog.Logger) (iamv1.IamServiceClient, func(), error) {
	// 通过 Nacos 服务发现 "wms.iam"，完全不写死 IP 和端口！
	// 所以这里的服务名必须和 iam 的服务名完全一致！
	conn, cleanup, err := pkgreg.DialGRPC(context.Background(), "wms.iam", d, logger)
	if err != nil {
		return nil, nil, err
	}
	return iamv1.NewIamServiceClient(conn), cleanup, nil
}
