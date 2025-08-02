package log

import (
	"context"
	"fmt"
	"io"

	"go.uber.org/zap/zapcore"
)

type (
	// Fields is a map alias
	Fields = map[string]any

	Option  func(*Options)
	Options struct {
		Level           Level
		Format          string
		Fields          Fields
		Out             io.Writer
		CallerSkipCount int
		FullPathCaller  bool
		Context         context.Context
	}
	Level string
)

const (
	// DebugLevel logs are typically voluminous, and are usually disabled in production.
	DebugLevel = "debug"
	// InfoLevel is the default logging priority.
	InfoLevel = "info"
	// WarnLevel logs are more important than Info, but don't need individual human review.
	WarnLevel = "warn"
	// ErrorLevel logs are high-priority. If an application is running smoothly,
	// it shouldn't generate any error-level logs.
	ErrorLevel = "error"
	// PanicLevel logs a message, then panics.
	PanicLevel = "panic"
	// FatalLevel logs a message, then calls os.Exit(1).
	FatalLevel = "fatal"

	ConsoleFormat = "console"
	JSONFormat    = "json"
)

// WithFields set default fields for the logger
func WithFields(fields Fields) Option {
	return func(options *Options) {
		options.Fields = fields
	}
}

// WithLevel set default level for the logger
func WithLevel(level string) Option {
	return func(options *Options) {
		options.Level = Level(level)
	}
}

// WithFormat set default environment for the logger
func WithFormat(format string) Option {
	return func(options *Options) {
		options.Format = format
	}
}

// WithOutput set output for the logger
func WithOutput(out io.Writer) Option {
	return func(options *Options) {
		options.Out = out
	}
}

// WithCallerSkipCount set caller skip count for logger. Skip count is a number stack frames to get caller information.
func WithCallerSkipCount(skip int) Option {
	return func(options *Options) {
		options.CallerSkipCount = skip
	}
}

func WithCallerPathType(isFullPath bool) Option {
	return func(options *Options) {
		options.FullPathCaller = isFullPath
	}
}

// ToZapLevel return a zap level, if level is invalid it will return info level
func (l Level) ToZapLevel() (zapcore.Level, error) {
	switch l {
	case DebugLevel:
		return zapcore.DebugLevel, nil
	case InfoLevel:
		return zapcore.InfoLevel, nil
	case WarnLevel:
		return zapcore.WarnLevel, nil
	case ErrorLevel:
		return zapcore.ErrorLevel, nil
	case PanicLevel:
		return zapcore.PanicLevel, nil
	case FatalLevel:
		return zapcore.FatalLevel, nil
	}
	return zapcore.InfoLevel, fmt.Errorf("unknown level string: '%s'", l)

}

func fieldsToSlice(fields Fields) []any {
	var temp []any
	for k, v := range fields {
		temp = append(temp, k, v)
	}
	return temp
}
