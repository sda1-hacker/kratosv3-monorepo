//go:build wireinject
// +build wireinject

package main

import (
	"log/slog"

	"kratosv3-monorepo/app/todo/internal/biz"
	"kratosv3-monorepo/app/todo/internal/conf"
	"kratosv3-monorepo/app/todo/internal/data"
	"kratosv3-monorepo/app/todo/internal/server"
	"kratosv3-monorepo/app/todo/internal/service"

	"github.com/google/wire"
)

func wireApp(*conf.App, *conf.Server, *conf.Data, *conf.Registry, *slog.Logger) (*appBundle, func(), error) {
	panic(wire.Build(server.ProviderSet, data.ProviderSet, biz.ProviderSet, service.ProviderSet, newAppBundle))
}
