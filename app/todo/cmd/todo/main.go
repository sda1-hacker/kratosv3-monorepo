package main

import (
	"context"
	"encoding/json"
	"errors"
	"flag"
	"log/slog"
	"net/http"
	"os"
	"time"

	"kratosv3-monorepo/app/todo/internal/conf"
	"kratosv3-monorepo/app/todo/internal/data"
	"kratosv3-monorepo/pkg/logx"
	"kratosv3-monorepo/pkg/otelx"

	"github.com/go-kratos/kratos/v3"
	"github.com/go-kratos/kratos/v3/config"
	"github.com/go-kratos/kratos/v3/config/env"
	"github.com/go-kratos/kratos/v3/config/file"
	"github.com/go-kratos/kratos/v3/log"
	kregistry "github.com/go-kratos/kratos/v3/registry"
	"github.com/go-kratos/kratos/v3/transport/grpc"
	"github.com/prometheus/client_golang/prometheus/promhttp"

	_ "go.uber.org/automaxprocs"
)

var (
	Name            = "app.todo" // 默认值，启动时优先读取 config.yaml 的 app.name（复制模板新建服务时只需改配置文件即可）
	Version         string       // 支持编译期 -ldflags "-X main.Version=..." 注入，未注入时读取 app.version
	flagconf        string
	flagAddr        string
	flagMetricsAddr string

	id, _ = os.Hostname()
)

func init() {
	flag.StringVar(&flagconf, "conf", "../../configs", "config path, eg: -conf config.yaml")
	flag.StringVar(&flagAddr, "addr", "", "override grpc addr, eg: -addr 0.0.0.0:9012")
	flag.StringVar(&flagMetricsAddr, "metrics-addr", "", "override ops metrics addr, eg: -metrics-addr :9112")
}

type appBundle struct {
	app        *kratos.App
	readyCheck data.HealthChecker
}

func newAppBundle(logger *slog.Logger, gs *grpc.Server, rr kregistry.Registrar, readyCheck data.HealthChecker) *appBundle {
	app := kratos.New(
		kratos.ID(id),
		kratos.Name(Name),
		kratos.Version(Version),
		kratos.Metadata(map[string]string{}),
		kratos.Logger(logger),
		kratos.Server(gs),
		kratos.Registrar(rr),
	)
	return &appBundle{app: app, readyCheck: readyCheck}
}

func main() {
	flag.Parse()

	c := config.New(
		config.WithSource(
			file.NewSource(flagconf),
			env.NewSource(),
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
	if v := bc.GetApp().GetName(); v != "" {
		Name = v
	}
	if Version == "" {
		if v := bc.GetApp().GetVersion(); v != "" {
			Version = v
		} else {
			Version = "v1.0.0"
		}
	}
	if flagAddr != "" {
		bc.Server.Grpc.Addr = flagAddr
	}
	id = Name + "-" + bc.Server.Grpc.Addr

	// 1. 统一结构化日志（自动提取 TraceID/SpanID）
	lc := bc.GetLog()
	logger, _ := logx.New(logx.Options{
		Level:          lc.GetLevel(),
		Format:         lc.GetFormat(),
		AddSource:      lc.GetAddSource(),
		ServiceID:      id,
		ServiceName:    Name,
		ServiceVersion: Version,
	})
	log.SetDefault(logger)

	// 2. 统一可观测性初始化（Tracing + Prometheus Metrics）
	oc := bc.GetObservability()
	cleanupOtel, err := otelx.Init(context.Background(), otelx.Options{
		Enabled:        oc.GetEnabled(),
		ServiceName:    Name,
		ServiceVersion: Version,
		OTLPEndpoint:   oc.GetOtlpEndpoint(),
		SampleRatio:    oc.GetSampleRatio(),
	}, logger)
	if err != nil {
		panic(err)
	}
	defer cleanupOtel()

	bundle, cleanup, err := wireApp(bc.App, bc.Server, bc.Data, bc.Registry, logger)
	if err != nil {
		panic(err)
	}
	defer cleanup()

	// 3. 独立运维端口（/metrics, /healthz, /readyz），不注册进 Nacos，进程退出时优雅关闭
	metricsAddr := oc.GetMetricsAddr()
	if flagMetricsAddr != "" {
		metricsAddr = flagMetricsAddr
	}
	if metricsAddr != "" {
		mux := http.NewServeMux()
		mux.Handle("/metrics", promhttp.Handler())
		mux.HandleFunc("/healthz", func(w http.ResponseWriter, _ *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			_ = json.NewEncoder(w).Encode(map[string]string{
				"status":  "ok",
				"service": Name,
			})
		})
		mux.HandleFunc("/readyz", func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
			defer cancel()
			if err := bundle.readyCheck(ctx); err != nil {
				w.WriteHeader(http.StatusServiceUnavailable)
				_ = json.NewEncoder(w).Encode(map[string]string{
					"status":  "not_ready",
					"service": Name,
					"error":   err.Error(),
				})
				return
			}
			_ = json.NewEncoder(w).Encode(map[string]string{
				"status":  "ready",
				"service": Name,
			})
		})

		opsSrv := &http.Server{
			Addr:              metricsAddr,
			Handler:           mux,
			ReadHeaderTimeout: 3 * time.Second,
		}
		go func() {
			logger.Info("todo ops server (/metrics, /healthz, /readyz) listening", slog.String("addr", metricsAddr))
			if err := opsSrv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
				logger.Error("todo ops server exited", slog.Any("err", err))
			}
		}()
		defer func() {
			shutdownCtx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
			defer cancel()
			_ = opsSrv.Shutdown(shutdownCtx)
		}()
	}

	if err := bundle.app.Run(); err != nil {
		panic(err)
	}
}
