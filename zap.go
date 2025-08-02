package log

import (
	"fmt"
	"os"

	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
)

func newZapEntry(opts Options) Logger {
	if opts.Out == nil {
		opts.Out = os.Stdout
	}
	warningMsg := ""
	level, err := opts.Level.ToZapLevel()
	if err != nil {
		warningMsg = fmt.Sprintf("defaulting to info level")

	}
	if opts.Format != ConsoleFormat && opts.Format != JSONFormat {
		if warningMsg != "" {
			warningMsg += ";"
		}
		warningMsg += fmt.Sprintf("unknown %s logger format, defaulting to %s format", opts.Format, JSONFormat)
		opts.Format = JSONFormat
	}
	core := zapcore.NewCore(newEncoder(opts), zapcore.AddSync(opts.Out), level)
	if opts.CallerSkipCount == 0 {
		opts.CallerSkipCount = 1
	}
	logger := zap.New(
		core,
		zap.AddCaller(),
		zap.AddCallerSkip(opts.CallerSkipCount),
	)
	if warningMsg != "" {
		logger.Warn(warningMsg)
	}
	w := wrapper{logger: logger.Sugar()}
	if len(opts.Fields) > 0 {
		w.logger = w.logger.With(fieldsToSlice(opts.Fields)...)
	}
	return &w
}

// newEncoder returns new Zap encoder with config, format JSON by default.
func newEncoder(opts Options) zapcore.Encoder {
	encodeCaller := zapcore.FullCallerEncoder
	if !opts.FullPathCaller {
		encodeCaller = zapcore.ShortCallerEncoder
	}
	config := zapcore.EncoderConfig{
		MessageKey:   "message",
		LevelKey:     "level",
		TimeKey:      "time",
		CallerKey:    "caller",
		EncodeLevel:  zapcore.CapitalLevelEncoder,
		EncodeTime:   zapcore.TimeEncoderOfLayout("2006-01-02T15:04:05.999"),
		EncodeCaller: encodeCaller,
	}

	if opts.Format == ConsoleFormat {
		return zapcore.NewConsoleEncoder(config)
	}
	return zapcore.NewJSONEncoder(config)
}
