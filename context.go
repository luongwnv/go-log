package log

import "context"

type loggerKey struct{}

// NewCtx return a new logger context
func NewCtx(ctx context.Context, logger Logger) context.Context {
	if logger == nil {
		logger = defaultLogger
	}
	return context.WithValue(ctx, loggerKey{}, logger)
}

// FromCtx get logger form context, if context does not have logger
// it will return default logger
func FromCtx(ctx context.Context) Logger {
	if ctx == nil {
		return defaultLogger
	}
	if logger, ok := ctx.Value(loggerKey{}).(Logger); ok {
		return logger
	}
	return defaultLogger
}
