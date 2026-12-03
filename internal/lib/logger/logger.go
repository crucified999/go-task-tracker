package logger

import (
	"log/slog"
	"os"
)

type AppLogger interface {
	Debug(message string, args ...any)
	Info(message string, args ...any)
	Warn(message string, args ...any)
	Error(message string, args ...any)
}

type loggerAdapter struct {
	l *slog.Logger
}

func NewAppLogger(logLevel LogLevel, logType LogType) AppLogger {
	switch (logType) {
	case TEXT:
		return newWithHandler(slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{
			Level: castLogLevelToSlogLeveler(logLevel),
		}))
	case JSON:
		return newWithHandler(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{
			Level: castLogLevelToSlogLeveler(logLevel),
		}))
	}
	return nil
}

func newWithHandler(handler slog.Handler) AppLogger {
	return &loggerAdapter{
		l: slog.New(handler),
	}
}

func (la *loggerAdapter) Debug(message string, args ...any) { la.l.Debug(message, args...) }

func (la *loggerAdapter) Info(message string, args ...any) { la.l.Info(message, args...) }

func (la *loggerAdapter) Warn(message string, args ...any) { la.l.Warn(message, args...) }

func (la *loggerAdapter) Error(message string, args ...any) { la.l.Error(message, args...) }

func castLogLevelToSlogLeveler(level LogLevel) slog.Level {
	switch (level) {
	case DEBUG:
		return slog.LevelDebug
	case INFO:
		return slog.LevelInfo
	case WARN:
		return slog.LevelWarn
	case ERROR:
		return slog.LevelError
	default:
		return slog.LevelInfo
	}
}
