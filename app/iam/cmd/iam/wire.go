//go:build wireinject
// +build wireinject

// The build tag makes sure the stub is not built in the final build.

package main

import (
	"log/slog"

	"kratosv3-monorepo/app/iam/internal/biz"
	"kratosv3-monorepo/app/iam/internal/conf"
	"kratosv3-monorepo/app/iam/internal/data"
	"kratosv3-monorepo/app/iam/internal/server"
	"kratosv3-monorepo/app/iam/internal/service"

	"github.com/google/wire"
)

// wireApp init kratos application bundle with real readiness probe.
func wireApp(*conf.App, *conf.Server, *conf.Data, *conf.Registry, *conf.Auth, *slog.Logger) (*appBundle, func(), error) {
	panic(wire.Build(server.ProviderSet, data.ProviderSet, biz.ProviderSet, service.ProviderSet, newAppBundle))
}
