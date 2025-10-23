package common

import (
	"context"
	"log/slog"
	"os"
	"time"

	"github.com/aws/aws-lambda-go/events"
)

type Logger struct {
	*slog.Logger
}

func NewLogger() *Logger {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{
		Level: slog.LevelInfo,
	}))
	return &Logger{Logger: logger}
}

func (l *Logger) WithRequestID(ctx context.Context, requestID string) *Logger {
	newLogger := l.With(slog.String("request_id", requestID))
	return &Logger{Logger: newLogger}
}

func (l *Logger) LogRequest(ctx context.Context, request events.APIGatewayProxyRequest) {
	l.InfoContext(ctx, "Lambda request",
		slog.String("method", request.HTTPMethod),
		slog.String("path", request.Path),
		slog.String("user_agent", request.Headers["User-Agent"]),
		slog.String("source_ip", request.RequestContext.Identity.SourceIP),
		slog.Time("timestamp", time.Now()),
	)
}

func (l *Logger) LogResponse(ctx context.Context, response events.APIGatewayProxyResponse, duration time.Duration) {
	l.InfoContext(ctx, "Lambda response",
		slog.Int("status_code", response.StatusCode),
		slog.Duration("duration", duration),
		slog.Time("timestamp", time.Now()),
	)
}

func (l *Logger) LogError(ctx context.Context, err error, message string) {
	attrs := []any{
		slog.Time("timestamp", time.Now()),
	}
	if err != nil {
		attrs = append(attrs, slog.String("error", err.Error()))
	}
	l.ErrorContext(ctx, message, attrs...)
}
