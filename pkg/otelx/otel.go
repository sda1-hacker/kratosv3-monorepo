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

// Init 统一初始化 OpenTelemetry Tracing（上报 Jaeger）与 Metrics（暴露给 Prometheus）
func Init(ctx context.Context, serviceName, serviceVersion, otlpEndpoint string, logger *slog.Logger) (func(), error) {
	res := resource.NewWithAttributes(
		"",
		attribute.String("service.name", serviceName),
		attribute.String("service.version", serviceVersion),
	)

	// 1. 初始化 Tracing：通过 OTLP gRPC (4317) 批量上报 Span 到 Jaeger
	traceExp, err := otlptracegrpc.New(ctx,
		otlptracegrpc.WithEndpoint(otlpEndpoint),
		otlptracegrpc.WithInsecure(),
	)
	if err != nil {
		return nil, fmt.Errorf("create otlp trace exporter failed: %w", err)
	}
	tp := sdktrace.NewTracerProvider(
		sdktrace.WithBatcher(traceExp),
		sdktrace.WithResource(res),
	)
	otel.SetTracerProvider(tp)

	// ⚠️ 核心！注册 W3C TraceContext 传播器，否则跨服务 TraceID 传不过去！
	otel.SetTextMapPropagator(propagation.NewCompositeTextMapPropagator(
		propagation.TraceContext{},
		propagation.Baggage{},
	))

	// 2. 初始化 Metrics：对接 Prometheus Exporter + Kratos 标准延迟直方图分桶
	promExp, err := otelprom.New()
	if err != nil {
		_ = tp.Shutdown(ctx)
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

	// 3. 优雅关闭：进程退出前把缓冲区里未发送的 Span 全部刷完，不丢数据
	cleanup := func() {
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		logger.Info("shutting down otel providers")
		_ = tp.Shutdown(shutdownCtx)
		_ = mp.Shutdown(shutdownCtx)
	}
	return cleanup, nil
}

// ServerMetricsMiddleware 构造 Kratos 官方服务端指标中间件（自动统计 QPS、状态码与延迟）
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
