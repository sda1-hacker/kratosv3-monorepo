package main

import (
	"context"
	"flag"
	"github.com/prometheus/client_golang/prometheus/promhttp"
	"kratosv3-monorepo/pkg/otelx"
	"log/slog"
	"net/http"
	"os"

	"kratosv3-monorepo/app/iam/internal/conf"

	"github.com/go-kratos/kratos/contrib/otel/v3/tracing"
	"github.com/go-kratos/kratos/v3"
	"github.com/go-kratos/kratos/v3/config"
	"github.com/go-kratos/kratos/v3/config/env"
	"github.com/go-kratos/kratos/v3/config/file"
	"github.com/go-kratos/kratos/v3/log"
	kregistry "github.com/go-kratos/kratos/v3/registry"
	"github.com/go-kratos/kratos/v3/transport/grpc"

	_ "go.uber.org/automaxprocs"
)

var (
	Name     = "wms.iam" // 注册到 Nacos 的服务名！
	Version  = "v1.0.0"
	flagconf string
	flagAddr string

	id, _ = os.Hostname()
)

func init() {
	// go run ./app/iam/cmd/iam -conf ./app/iam/configs
	flag.StringVar(&flagconf, "conf", "../../configs", "config path, eg: -conf config.yaml")
	flag.StringVar(&flagAddr, "addr", "", "override grpc addr, eg: -addr 0.0.0.0:9011")
}

func newApp(logger *slog.Logger, gs *grpc.Server, rr kregistry.Registrar) *kratos.App {
	return kratos.New(
		kratos.ID(id),
		kratos.Name(Name),
		kratos.Version(Version),
		kratos.Metadata(map[string]string{}),
		kratos.Logger(logger),
		kratos.Server(gs),
		kratos.Registrar(rr), // 👈 启动自动注册 Nacos，退出自动摘除！
	)
}

func main() {
	flag.Parse()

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
	if flagAddr != "" {
		bc.Server.Grpc.Addr = flagAddr
	}
	// 用监听地址区分本机多实例 ID，防止 Etcd 注册 Key 冲突
	id = Name + "-" + bc.Server.Grpc.Addr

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

	// 引入 otelx
	cleanupOtel, err := otelx.Init(context.Background(), Name, Version, "127.0.0.1:4317", logger)
	if err != nil {
		panic(err)
	}
	defer cleanupOtel()

	// 暴露 Prometheus 抓取端口 :9100/metrics
	go func() {
		mux := http.NewServeMux()
		mux.Handle("/metrics", promhttp.Handler())
		_ = http.ListenAndServe(":9100", mux)
	}()

	app, cleanup, err := wireApp(bc.Server, bc.Data, bc.Registry, bc.Auth, logger)
	if err != nil {
		panic(err)
	}
	defer cleanup()

	if err := app.Run(); err != nil {
		panic(err)
	}
}
