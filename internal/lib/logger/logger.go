package logger

import (
	"log/slog"
	"task-tracker/internal/config"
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

func NewAppLogger(config config.Config) AppLogger {

	return nil
}

func NewHandler(handler slog.Handler) AppLogger {
	return &loggerAdapter{
		l: slog.New(handler),
	}
}

func (la *loggerAdapter) Debug(message string, args ...any) { la.l.Debug(message, args...) }

func (la *loggerAdapter) Info(message string, args ...any) { la.l.Info(message, args...) }

func (la *loggerAdapter) Warn(message string, args ...any) { la.l.Warn(message, args...) }

func (la *loggerAdapter) Error(message string, args ...any) { la.l.Error(message, args...) }