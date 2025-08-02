# Structured, leveled logging package

## 
- using default logger:

```go
import "ocm/pkg/log"

log.info("message")

```

- using logger with options

```go
import 	"ocm/pkg/log"

hostname, _ := os.Hostname()

logger, err := log.NewLogger(
    log.WithLevel(log.Level(level)),
    log.WithFormat(format),
    log.WithOutput(os.Stdout),
    log.WithStandardInfo(info),
)

if err != nil {
    log.Panicf("create logger %s", err)
}

```

- console format

```text
2022-11-21T12:35:40.416+0700    INFO    app/main.go:52  Relational DB connect successful
2022-11-21T12:35:40.416+0700    WARN    app/main.go:65  Redis off by setting

```

- json

```json lines
{"level":"INFO","time":"2022-11-21T12:34:41.966+0700","caller":"app/main.go:52","message":"Relational DB connect successful"}
{"level":"WARN","time":"2022-11-21T12:34:41.966+0700","caller":"app/main.go:65","message":"Redis off by setting"}

```
### Logger and context

- Set the logger to context
    - `newCtx := NewCtx(ctx, logger)`
- Get the logger from context
  - `logger := FromCtx(ctx)`
```go
func TestNewContext(t *testing.T) {
	ctx := context.Background()
	logger, _ := NewLogger(
		WithFields(Fields{
			"request_id": "request id from client or auto generate",
		}),
	)
	newCtx := NewCtx(ctx, logger)
	childLogger := Child(newCtx)

	if logger != childLogger {
		t.Error("the logger from context and is not same")
	}
}

func Child(ctx context.Context) Logger {
	logger := FromCtx(ctx)
	logger.Info("log from child")
	return logger
}

```
