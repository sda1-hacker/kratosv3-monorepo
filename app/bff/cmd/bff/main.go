package main

import (
	"context"
	"flag"
	"log/slog"
	"os"

	"kratosv3-monorepo/app/bff/internal/conf"
	"kratosv3-monorepo/app/bff/internal/data"
	"kratosv3-monorepo/pkg/configx"
	"kratosv3-monorepo/pkg/logx"
	pkgmw "kratosv3-monorepo/pkg/middleware"
	"kratosv3-monorepo/pkg/otelx"

	"github.com/go-kratos/kratos/v3"
	"github.com/go-kratos/kratos/v3/config"
	"github.com/go-kratos/kratos/v3/config/env"
	"github.com/go-kratos/kratos/v3/config/file"
	"github.com/go-kratos/kratos/v3/log"
	"github.com/go-kratos/kratos/v3/transport/http"

	_ "go.uber.org/automaxprocs"
)

var (
	Name     = "app.bff" // 默认值，启动时优先读取 config.yaml 的 app.name（支持 APP_NAME 环境变量覆盖）
	Version  string      // 支持编译期 -ldflags "-X main.Version=..." 注入，未注入时读取 app.version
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
		kratos.Server(hs),
	)
}

func main() {
	flag.Parse()

	// 1. 加载本地启动配置（Bootstrap）与环境变量覆盖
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

	// 2. 初始化可动态调级的结构化日志（支持 Nacos 热更新日志级别）
	lc := bc.GetLog()
	logger, levelCtrl := logx.New(logx.Options{
		Level:          lc.GetLevel(),
		Format:         lc.GetFormat(),
		AddSource:      lc.GetAddSource(),
		ServiceID:      id,
		ServiceName:    Name,
		ServiceVersion: Version,
	})
	log.SetDefault(logger)

	// 3. 初始化可观测性（OpenTelemetry Tracing + Prometheus Metrics）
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

	// 4. 初始化可选 Redis 客户端与双模式动态路由限流管理器（Local 内存 + Redis Lua 集群）
	rdb, cleanupRedis := data.NewOptionalRedisClient(bc.Data, logger)
	defer cleanupRedis()
	rateLimitMgr := pkgmw.NewRateLimitManager(rdb, logger)

	// 5. 连接 Nacos 动态配置中心并监听热更新（实时生效：维护模式、注册开关、日志级别、全路由双模式限流规则）
	nc := bc.GetRegistry().GetNacos()
	dataID := nc.GetDynamicDataId()
	if dataID == "" {
		dataID = "bff-dynamic.yaml"
	}
	nacosSrc, closeNacosCfg, err := configx.NewNacosSource(configx.NacosConfigOption{
		Addr:        nc.GetAddr(),
		Port:        nc.GetPort(),
		NamespaceID: nc.GetNamespaceId(),
		Group:       nc.GetGroup(),
		DataID:      dataID,
		TimeoutMs:   nc.GetTimeoutMs(),
		LogDir:      nc.GetLogDir(),
		CacheDir:    nc.GetCacheDir(),
		LogLevel:    nc.GetLogLevel(),
	}, logger)
	if err != nil {
		panic(err)
	}
	defer closeNacosCfg()

	defaultDyn := conf.DefaultDynamicSettings(lc.GetLevel())
	// 将内存默认源置于 Nacos 源之前合并：即使全新 Nacos 尚未建 bff-dynamic.yaml 也能正常启动并保持 Watch 热更新监听
	dynCfg := config.New(config.WithSource(
		configx.NewDefaultSource("dynamic", defaultDyn),
		nacosSrc,
	))
	defer dynCfg.Close()
	if err := dynCfg.Load(); err != nil {
		logger.Warn("load nacos dynamic config failed, continuing with defaults", slog.String("data_id", dataID), slog.Any("err", err))
	}

	dynHolder, err := configx.NewDynamicHolder(
		dynCfg,
		"dynamic",
		defaultDyn,
		logger,
		func(next conf.DynamicSettings) {
			if next.LogLevel != "" {
				levelCtrl.Set(next.LogLevel)
			}
			rateLimitMgr.Update(next.RateLimit)
		},
	)
	if err != nil {
		panic(err)
	}

	app, cleanup, err := wireApp(bc.App, bc.Server, bc.Registry, bc.Clients, bc.Auth, dynHolder, rateLimitMgr, rdb, logger)
	if err != nil {
		panic(err)
	}
	defer cleanup()

	if err := app.Run(); err != nil {
		panic(err)
	}
}
