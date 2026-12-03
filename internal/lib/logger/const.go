package logger

type LogLevel string

type LogType string

const (
	LOG_LEVEL = "LOG_LEVEL"
	LOG_TYPE  = "LOG_TYPE"
)

const (
	DEBUG LogLevel = "DEBUG"
	INFO LogLevel = "INFO"
	WARN LogLevel = "WARN"
	ERROR LogLevel = "ERROR"
)

const (
	JSON LogType = "JSON"
	TEXT LogType = "TEXT"
)

var LogLevels []LogLevel = []LogLevel{ DEBUG, INFO, WARN, ERROR }

var LogTypes []LogType = []LogType{ JSON, TEXT }
