package log

import (
	"context"
	"os"
	"testing"
)

func BenchmarkLogSingleStr(b *testing.B) {
	logger := NewLogger()
	for i := 0; i < b.N; i++ {
		logger.Info("benchmark")
	}
}

func BenchmarkLogWithFields(b *testing.B) {

	logger := NewLogger(
		WithLevel("debug"),
		WithFormat("json"),
		WithOutput(os.Stdout),
		WithFields(Fields{
			"custom": "value",
		}),
	)

	for i := 0; i < b.N; i++ {
		logger.Info("benchmark")
	}
}

func TestNewContext(t *testing.T) {
	ctx := context.Background()
	logger := NewLogger(
		WithFields(Fields{
			"request_id": "request id from client or auto generate",
		}),
		WithCallerSkipCount(1),
	)
	newCtx := NewCtx(ctx, logger)
	childLogger := Child(newCtx)

	if logger != childLogger {
		t.Error("the logger from context and is not same")
	}
}

func Child(ctx context.Context) Logger {
	logger := FromCtx(ctx)
	logger.With(Fields{
		"customKey": "customValue",
	}).Info("log from child")

	return logger
}
