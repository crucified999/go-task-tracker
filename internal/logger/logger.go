package logger

type AppLogger interface {
	Debug(message string, args ...any)
	Info(message string, args ...any)
	Warn(message string, args ...any)
	Error(message string, args ...any)
	With(args ...any) AppLogger
	WithGroup(name string) AppLogger
}
