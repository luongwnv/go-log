package log

import (
	"os"
)

var (
	// defaultLogger is a default logger for package log
	defaultLogger = NewLogger(
		WithCallerSkipCount(2),
		WithLevel("info"),
		WithFormat("json"),
		WithOutput(os.Stdout),
	)
)

// SetDefaultLogger set global logger
func SetDefaultLogger(l Logger) {
	defaultLogger = l
}

// NewLogger builds a new logger based on options
// default setting: log level: INFO, log format: JSON
func NewLogger(opts ...Option) Logger {
	h := wrapper{}
	for _, o := range opts {
		o(&h.opts)
	}
	return newZapEntry(h.opts)
}

func Debug(v ...any) {
	defaultLogger.Debug(v...)
}

func Info(v ...any) {
	defaultLogger.Info(v...)
}

func Warn(v ...any) {
	defaultLogger.Warn(v...)
}

func Error(v ...any) {
	defaultLogger.Error(v...)
}

func Panic(v ...any) {
	defaultLogger.Panic(v...)
}

func Infof(template string, v ...any) {
	defaultLogger.Infof(template, v...)
}

func Debugf(template string, v ...any) {
	defaultLogger.Debugf(template, v...)
}

func Warnf(template string, v ...any) {
	defaultLogger.Warnf(template, v...)
}

func Errorf(template string, v ...any) {
	defaultLogger.Errorf(template, v...)
}

func Panicf(template string, v ...any) {
	defaultLogger.Panicf(template, v...)
}

func With(fields Fields) Logger {
	return defaultLogger.With(fields)
}
