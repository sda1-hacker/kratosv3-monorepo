package server

import (
	"log/slog"

	"kratosv3-monorepo/app/todo/internal/conf"
	pkgreg "kratosv3-monorepo/pkg/registry"

	kregistry "github.com/go-kratos/kratos/v3/registry"
)

func NewRegistrar(c *conf.Registry, logger *slog.Logger) (kregistry.Registrar, func(), error) {
	nc := c.GetNacos()
	return pkgreg.NewNacosRegistrar(pkgreg.NacosConfig{
		Addr:        nc.GetAddr(),
		Port:        nc.GetPort(),
		NamespaceID: nc.GetNamespaceId(),
		Group:       nc.GetGroup(),
		TimeoutMs:   nc.GetTimeoutMs(),
		LogDir:      nc.GetLogDir(),
		CacheDir:    nc.GetCacheDir(),
		LogLevel:    nc.GetLogLevel(),
	}, logger)
}
