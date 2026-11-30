package config

type LogLevel string

type LogType string

const (
	LOG_LEVEL = "LOG_LEVEL"
	LOG_TYPE  = "LOG_TYPE"
)

var logLevels []LogLevel = []LogLevel{ "DEBUG", "INFO", "WARN", "ERROR" }

var logTypes []LogType = []LogType{ "JSON", "TEXT" }
