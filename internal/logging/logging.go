// Package logging 统一应用日志输出。
//
// 采用结构化日志（Go 标准库 log/slog），默认以 JSON 写入 stdout，
// 便于容器环境下的日志采集（Loki / ELK / 云厂商日志服务）直接解析。
//
// 环境变量：
//
//	LOG_LEVEL   debug|info|warn|error，默认 info
//	LOG_FORMAT  json|console，默认 json（本地开发可用 console 便于阅读）
//	LOG_SOURCE  1 时在日志中带上调用位置，默认关闭
package logging

import (
	"context"
	"io"
	"log"
	"log/slog"
	"os"
	"strings"
	"sync"
)

// ServiceName 出现在每条日志的 service 字段
const ServiceName = "navigator"

var (
	initOnce sync.Once
	logger   *slog.Logger
)

// Init 初始化全局日志器，可重复调用（幂等）
func Init(version string) *slog.Logger {
	initOnce.Do(func() {
		level := parseLevel(os.Getenv("LOG_LEVEL"))
		format := strings.ToLower(strings.TrimSpace(os.Getenv("LOG_FORMAT")))
		if format == "" {
			format = "json"
		}

		opts := &slog.HandlerOptions{
			Level:     level,
			AddSource: os.Getenv("LOG_SOURCE") == "1",
			ReplaceAttr: func(groups []string, a slog.Attr) slog.Attr {
				// 统一时间格式为 RFC3339，便于各类采集器解析
				if a.Key == slog.TimeKey && len(groups) == 0 {
					if t, ok := a.Value.Any().(interface{ Format(string) string }); ok {
						return slog.String("time", t.Format("2006-01-02T15:04:05.000Z07:00"))
					}
				}
				return a
			},
		}

		var handler slog.Handler
		if format == "console" {
			handler = slog.NewTextHandler(os.Stdout, opts)
		} else {
			handler = slog.NewJSONHandler(os.Stdout, opts)
		}

		logger = slog.New(handler).With(
			slog.String("service", ServiceName),
			slog.String("version", version),
		)
		slog.SetDefault(logger)

		// 让仍在用标准库 log 的地方（历史代码）也输出结构化日志，
		// 避免同一进程出现两种日志格式。
		log.SetFlags(0)
		log.SetOutput(&stdLogAdapter{logger: logger})
	})

	return logger
}

// L 返回全局日志器
func L() *slog.Logger {
	if logger == nil {
		return Init("dev")
	}
	return logger
}

func parseLevel(raw string) slog.Level {
	switch strings.ToLower(strings.TrimSpace(raw)) {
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

// stdLogAdapter 把标准库 log 的输出转成结构化日志
type stdLogAdapter struct {
	logger *slog.Logger
}

func (a *stdLogAdapter) Write(p []byte) (int, error) {
	msg := strings.TrimRight(string(p), "\n")
	if msg == "" {
		return len(p), nil
	}

	// 粗略分级：包含失败/错误关键字时记为 error，便于告警与筛选
	lower := strings.ToLower(msg)
	// 以 [debug] 前缀标记的日志直接降级，避免高频探针刷屏
	if strings.HasPrefix(lower, "[debug]") {
		a.logger.Debug(strings.TrimSpace(msg[len("[debug]"):]))
		return len(p), nil
	}

	switch {
	case strings.Contains(lower, "失败") || strings.Contains(lower, "错误") || strings.Contains(lower, "error") || strings.Contains(lower, "failed"):
		a.logger.Error(msg)
	case strings.Contains(lower, "警告") || strings.Contains(lower, "warn"):
		a.logger.Warn(msg)
	default:
		a.logger.Info(msg)
	}
	return len(p), nil
}

// WithRequest 为请求上下文补充追踪字段
func WithRequest(reqID, method, path, ip string) *slog.Logger {
	return L().With(
		slog.String("request_id", reqID),
		slog.String("http_method", method),
		slog.String("http_path", path),
		slog.String("client_ip", ip),
	)
}

// Ensure io import is used even when adapter changes
var _ io.Writer = (*stdLogAdapter)(nil)

// Ctx 预留：后续接入 trace 时可从 context 提取 trace_id
func Ctx(ctx context.Context) *slog.Logger {
	return L().With(slog.Any("ctx", ctx))
}
