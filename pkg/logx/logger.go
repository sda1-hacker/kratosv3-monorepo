package logx

import (
	"log/slog"
	"os"
	"strings"

	"github.com/go-kratos/kratos/contrib/otel/v3/tracing"
	"github.com/go-kratos/kratos/v3/log"
)

// Options 日志初始化配置（全部来自 config.yaml，零硬编码）
type Options struct {
	ServiceID      string // 实例唯一标识（通常为 主机名 或 服务名+监听端口）
	ServiceName    string // 微服务名（如 app.bff / app.iam）
	ServiceVersion string // 版本号（如 v1.0.0）
	Level          string // 初始日志级别：debug / info / warn / error
	Format         string // 输出格式：text（本地开发可读）或 json（生产接 ELK/Loki）
	AddSource      bool   // 是否打印源码文件名与行号
}

// LevelController 包装标准库 slog.LevelVar，支持运行期从配置中心无锁热切换日志级别
type LevelController struct {
	levelVar *slog.LevelVar
}

// Set 动态切换日志级别（并发安全）
func (c *LevelController) Set(level string) {
	if c == nil || c.levelVar == nil {
		return
	}
	c.levelVar.Set(parseLevel(level))
}

// New 创建带 OpenTelemetry TraceID 自动提取、可动态调级的 Kratos v3 slog.Logger
func New(opt Options) (*slog.Logger, *LevelController) {
	lv := new(slog.LevelVar)
	lv.Set(parseLevel(opt.Level))

	handlerOpts := &slog.HandlerOptions{
		AddSource: opt.AddSource,
		Level:     lv,
	}

	var handler slog.Handler
	if strings.EqualFold(opt.Format, "json") {
		handler = slog.NewJSONHandler(os.Stdout, handlerOpts)
	} else {
		handler = slog.NewTextHandler(os.Stdout, handlerOpts)
	}

	logger := log.NewLogger(
		handler,
		log.WithExtractor(tracing.TraceAttrs),
	).With(
		slog.String("service.id", opt.ServiceID),
		slog.String("service.name", opt.ServiceName),
		slog.String("service.version", opt.ServiceVersion),
	)
	log.SetDefault(logger)

	return logger, &LevelController{levelVar: lv}
}

func parseLevel(level string) slog.Level {
	switch strings.ToLower(strings.TrimSpace(level)) {
	case "debug":
		return slog.LevelDebug
	case "warn", "warning":
		return slog.LevelWarn
	case "error":
		return slog.LevelError
	default:
		return slog.LevelInfo
	}
}
