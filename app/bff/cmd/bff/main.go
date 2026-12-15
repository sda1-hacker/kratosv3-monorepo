package main

import (
	"context"
	"flag"
	"kratosv3-monorepo/pkg/otelx"
	"log/slog"
	"os"

	"kratosv3-monorepo/app/bff/internal/conf"
	"kratosv3-monorepo/pkg/configx"

	"github.com/go-kratos/kratos/contrib/otel/v3/tracing"
	"github.com/go-kratos/kratos/v3"
	"github.com/go-kratos/kratos/v3/config"
	"github.com/go-kratos/kratos/v3/config/env"
	"github.com/go-kratos/kratos/v3/config/file"
	"github.com/go-kratos/kratos/v3/log"
	"github.com/go-kratos/kratos/v3/transport/http"

	_ "go.uber.org/automaxprocs"
)

// go build -ldflags "-X main.Version=x.y.z"
var (
	// Name is the name of the compiled software.
	Name string = "wms.bff"
	// Version is the version of the compiled software.
	Version string
	// flagconf is the config flag.
	flagconf string

	id, _ = os.Hostname()
)

func init() {
	flag.StringVar(&flagconf, "conf", "../../configs", "config path, eg: -conf config.yaml")
}

func newApp(logger *slog.Logger, hs *http.Server) *kratos.App {
	return kratos.New(
		kratos.ID(id),
		kratos.Name(Name),
		kratos.Version(Version),
		kratos.Metadata(map[string]string{}),
		kratos.Logger(logger),
		kratos.Server(
			hs,
		),
	)
}

func main() {
	flag.Parse()
	logger := log.NewLogger(
		slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{
			AddSource: true,
			Level:     slog.LevelInfo,
		}),
		log.WithExtractor(tracing.TraceAttrs),
	).With(
		slog.String("service.id", id),
		slog.String("service.name", Name),
		slog.String("service.version", Version),
	)
	log.SetDefault(logger)

	// 引入 "context" 和 "kratosv3-monorepo/pkg/otelx"
	cleanupOtel, err := otelx.Init(context.Background(), Name, Version, "127.0.0.1:4317", logger)
	if err != nil {
		panic(err)
	}
	defer cleanupOtel()

	c := config.New(
		config.WithSource(
			file.NewSource(flagconf),
			env.NewSource("KRATOS"),
		),
	)
	defer c.Close()

	if err := c.Load(); err != nil {
		panic(err)
	}

	var bc conf.Bootstrap
	if err := c.Scan(&bc); err != nil {
		panic(err)
	}

	// 加载 Nacos 动态配置并开启 Watch 热更新
	nc := bc.Registry.GetNacos()
	nacosSrc, closeNacosCfg, err := configx.NewNacosSource(configx.NacosConfigOption{
		Addr:        nc.GetAddr(),
		Port:        nc.GetPort(),
		NamespaceID: nc.GetNamespaceId(),
		Group:       nc.GetGroup(),
		DataID:      "bff-dynamic.yaml",
	}, logger)
	if err != nil {
		panic(err)
	}
	defer closeNacosCfg()

	dynCfg := config.New(config.WithSource(nacosSrc))
	defer dynCfg.Close()
	if err := dynCfg.Load(); err != nil {
		panic(err)
	}

	dynHolder, err := configx.NewDynamicHolder(dynCfg, "dynamic", conf.DynamicSettings{
		MaintenanceMode: false,
		AllowRegister:   true,
	}, logger)
	if err != nil {
		panic(err)
	}

	app, cleanup, err := wireApp(bc.Server, bc.Registry, bc.Auth, dynHolder, logger)
	if err != nil {
		panic(err)
	}
	defer cleanup()

	// start and wait for stop signal
	if err := app.Run(); err != nil {
		panic(err)
	}
}
