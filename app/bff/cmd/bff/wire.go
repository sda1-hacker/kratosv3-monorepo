//go:build wireinject
// +build wireinject

package main

import (
	"log/slog"

	"kratosv3-monorepo/app/bff/internal/conf"
	"kratosv3-monorepo/app/bff/internal/data"
	"kratosv3-monorepo/app/bff/internal/server"
	"kratosv3-monorepo/app/bff/internal/service"
	pkgmw "kratosv3-monorepo/pkg/middleware"

	"github.com/go-kratos/kratos/v3"
	"github.com/google/wire"
	"github.com/redis/go-redis/v9"
)

func wireApp(
	*conf.App,
	*conf.Server,
	*conf.Registry,
	*conf.Clients,
	*conf.Auth,
	*conf.DynamicHolder,
	*pkgmw.RateLimitManager,
	*redis.Client,
	*slog.Logger,
) (*kratos.App, func(), error) {
	panic(wire.Build(server.ProviderSet, data.ProviderSet, service.ProviderSet, newApp))
}
