package log

import (
	"go.uber.org/zap"
)

type (
	Logger interface {
		// Infof log info with template message.
		Infof(template string, args ...any)

		// Debugf log debug with template message.
		Debugf(template string, args ...any)

		// Warnf log warning with template message.
		Warnf(template string, args ...any)

		// Errorf log error with template message.
		Errorf(template string, args ...any)

		// Panicf log with template message.
		Panicf(template string, args ...any)

		// Info log info.
		Info(args ...any)

		// Debug log debug.
		Debug(args ...any)

		// Warn log warning.
		Warn(args ...any)

		// Error log error.
		Error(args ...any)

		// Panic panic.
		Panic(args ...any)

		With(fields Fields) Logger
	}

	wrapper struct {
		logger *zap.SugaredLogger
		opts   Options
	}
)

func (w *wrapper) Info(args ...any) {
	w.logger.Info(args...)
}

func (w *wrapper) Debug(args ...any) {
	w.logger.Debug(args...)
}

func (w *wrapper) Warn(args ...any) {
	w.logger.Warn(args...)
}

func (w *wrapper) Error(args ...any) {
	w.logger.Error(args...)
}

func (w *wrapper) Panic(args ...any) {
	w.logger.Panic(args...)
}

func (w *wrapper) Infof(template string, args ...any) {
	w.logger.Infof(template, args...)
}

func (w *wrapper) Debugf(template string, args ...any) {
	w.logger.Debugf(template, args...)
}

func (w *wrapper) Warnf(template string, args ...any) {
	w.logger.Warnf(template, args...)
}

func (w *wrapper) Errorf(template string, args ...any) {
	w.logger.Errorf(template, args...)
}

func (w *wrapper) Panicf(template string, args ...any) {
	w.logger.Panicf(template, args...)
}

// With returns a new logger instance with fields
func (w *wrapper) With(f Fields) Logger {
	return &wrapper{logger: w.logger.With(fieldsToSlice(f)...)}
}
