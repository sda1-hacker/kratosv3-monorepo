package otelx

import (
	"context"
	"fmt"
	"log/slog"
	"time"

	kmetrics "github.com/go-kratos/kratos/contrib/otel/v3/metrics"
	"github.com/go-kratos/kratos/v3/middleware"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/exporters/otlp/otlptrace/otlptracegrpc"
	otelprom "go.opentelemetry.io/otel/exporters/prometheus"
	"go.opentelemetry.io/otel/propagation"
	sdkmetric "go.opentelemetry.io/otel/sdk/metric"
	"go.opentelemetry.io/otel/sdk/resource"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
)

// Options 可观测性配置（全部由配置文件驱动，零硬编码）
type Options struct {
	Enabled        bool    // 是否启用 Tracing OTLP 上报（本地无 Jaeger 时可设为 false，不影响 Prometheus 指标）
	ServiceName    string  // 上报给 Jaeger/Prometheus 的服务名（如 app.bff / app.iam）
	ServiceVersion string  // 服务版本号
	OTLPEndpoint   string  // Jaeger/OTel Collector 的 OTLP gRPC 地址（例如 127.0.0.1:4317）
	SampleRatio    float64 // 链路采样率 (0, 1]（开发环境建议 1.0，生产高流量环境可设 0.1）
}

// Init 统一初始化 OpenTelemetry Tracing（上报 Jaeger）与 Metrics（暴露给 Prometheus）
func Init(ctx context.Context, opt Options, logger *slog.Logger) (func(), error) {
	res := resource.NewWithAttributes(
		"",
		attribute.String("service.name", opt.ServiceName),
		attribute.String("service.version", opt.ServiceVersion),
	)

	var tp *sdktrace.TracerProvider
	if opt.Enabled && opt.OTLPEndpoint != "" {
		traceExp, err := otlptracegrpc.New(ctx,
			otlptracegrpc.WithEndpoint(opt.OTLPEndpoint),
			otlptracegrpc.WithInsecure(),
		)
		if err != nil {
			return nil, fmt.Errorf("create otlp trace exporter failed: %w", err)
		}
		ratio := opt.SampleRatio
		if ratio <= 0 || ratio > 1 {
			ratio = 1.0
		}
		tp = sdktrace.NewTracerProvider(
			sdktrace.WithBatcher(traceExp),
			sdktrace.WithSampler(sdktrace.ParentBased(sdktrace.TraceIDRatioBased(ratio))),
			sdktrace.WithResource(res),
		)
		otel.SetTracerProvider(tp)
	}

	// 注册 W3C TraceContext 传播器（无论是否上报 OTLP，保持 TraceID 跨服务透传）
	otel.SetTextMapPropagator(propagation.NewCompositeTextMapPropagator(
		propagation.TraceContext{},
		propagation.Baggage{},
	))

	// 初始化 Prometheus Metrics Exporter
	promExp, err := otelprom.New()
	if err != nil {
		if tp != nil {
			_ = tp.Shutdown(ctx)
		}
		return nil, fmt.Errorf("create prometheus exporter failed: %w", err)
	}
	mp := sdkmetric.NewMeterProvider(
		sdkmetric.WithResource(res),
		sdkmetric.WithReader(promExp),
		sdkmetric.WithView(
			kmetrics.DefaultSecondsHistogramView(kmetrics.DefaultServerSecondsHistogramName),
			kmetrics.DefaultSecondsHistogramView(kmetrics.DefaultClientSecondsHistogramName),
		),
	)
	otel.SetMeterProvider(mp)

	cleanup := func() {
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		logger.Info("shutting down otel providers")
		if tp != nil {
			_ = tp.Shutdown(shutdownCtx)
		}
		_ = mp.Shutdown(shutdownCtx)
	}
	return cleanup, nil
}

// ServerMetricsMiddleware 构造 Kratos 官方服务端指标中间件
func ServerMetricsMiddleware(meterName string) middleware.Middleware {
	meter := otel.Meter(meterName)
	requests, err := kmetrics.DefaultRequestsCounter(meter, kmetrics.DefaultServerRequestsCounterName)
	if err != nil {
		panic(err)
	}
	seconds, err := kmetrics.DefaultSecondsHistogram(meter, kmetrics.DefaultServerSecondsHistogramName)
	if err != nil {
		panic(err)
	}
	return kmetrics.Server(
		kmetrics.WithRequests(requests),
		kmetrics.WithSeconds(seconds),
	)
}

// ClientMetricsMiddleware 构造 Kratos 官方客户端指标中间件
func ClientMetricsMiddleware(meterName string) middleware.Middleware {
	meter := otel.Meter(meterName)
	requests, err := kmetrics.DefaultRequestsCounter(meter, kmetrics.DefaultClientRequestsCounterName)
	if err != nil {
		panic(err)
	}
	seconds, err := kmetrics.DefaultSecondsHistogram(meter, kmetrics.DefaultClientSecondsHistogramName)
	if err != nil {
		panic(err)
	}
	return kmetrics.Client(
		kmetrics.WithRequests(requests),
		kmetrics.WithSeconds(seconds),
	)
}
