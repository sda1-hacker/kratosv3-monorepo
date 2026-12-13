//go:build wireinject
// +build wireinject

package main

import (
	"log/slog"

	"kratosv3-monorepo/app/bff/internal/conf"
	"kratosv3-monorepo/app/bff/internal/data"
	"kratosv3-monorepo/app/bff/internal/server"
	"kratosv3-monorepo/app/bff/internal/service"

	"github.com/go-kratos/kratos/v3"
	"github.com/google/wire"
)

func wireApp(*conf.Server, *conf.Registry, *conf.Auth, *conf.DynamicHolder, *slog.Logger) (*kratos.App, func(), error) {
	panic(wire.Build(server.ProviderSet, data.ProviderSet, service.ProviderSet, newApp))
}
