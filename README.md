# gopkg

Shared utility library for Go microservices. Instead of copy-pasting boilerplate across services, import a helper package and wire it up with a few lines.

## Why this exists

Microservices share the same cross-cutting concerns: structured logging, gRPC middleware, HTTP clients with retry, RabbitMQ with auto-reconnect, etc. Duplicating these across repos creates drift — one service gets a bug fix, others don't. `gopkg` is the single source of truth for that shared layer.

## Requirements

- Go 1.24.0+

## Setup

### Import from GitHub

```bash
go get github.com/dangngochoainam/gopkg@<tag>
```

Releases are semver git tags. While the module is on `v0.x`, a breaking change bumps the minor version. A pushed tag is never moved or recreated: the Go module proxy caches it. Publish a new tag instead.

### Local development

To work on `gopkg` and a consuming service at the same time, use a `go.work` in the directory above both repos, so changes are picked up without publishing. In the `go-microservice` workspace, `scripts/task-start.sh` generates it for each task. Do not commit it.

## Development

```bash
# Verify all packages compile
make build

# Run all tests
make test

# Run tests for a specific package
make test-pkg PKG=httpclienthelper

# Tidy dependencies
make mod
```

## Packages

| Package | Purpose |
|---|---|
| `authhelper` | JWT generation and validation; session helpers |
| `commonhelper` | Shared constants (e.g. context key for trace ID) |
| `confighelper` | Config loading from YAML defaults and env, validation, `Secret` type that never prints its value |
| `copyhelper` | Struct copying via `jinzhu/copier`; protobuf copy utilities |
| `cursorhelper` | Cursor-based pagination encoding/decoding |
| `gormhelper` | GORM connection setup with functional options |
| `grpcclienthelper` | gRPC client connection factory |
| `grpcloggingmiddlewarehelper` | gRPC unary interceptor for structured request/response logging |
| `grpcmiddlewarehelper` | gRPC interceptors: trace ID injection, protovalidate (`BadRequest` + reason `VALIDATION_FAILED`), panic recovery, domain error → gRPC status with `ErrorInfo` (`ToStatus`, `ErrorUnaryServerInterceptor`) |
| `httpclienthelper` | HTTP client with retry, timeouts, base URL, default headers |
| `loghelper` | Zap logger initialisation; context-aware logger with trace ID |
| `objectstoragehelper` | MinIO client wrapper |
| `prometheushelper` | Prometheus metrics setup |
| `rabbitmqhelper` | Auto-reconnecting RabbitMQ connection, publisher, and consumer |
| `redisclienthelper` | Redis client setup with functional options |
| `responsehelper` | Kiểu lỗi trung lập `Error{Code, Reason, Message}` (`New`); `grpcmiddlewarehelper.ToStatus` đổi nó thành gRPC status |
| `serverhelper` | gRPC server factory with all middleware pre-wired; `WithServiceName` sets the `ErrorInfo` domain |
| `storagehelper` | In-memory key-value store |

## Usage example

```go
import "github.com/dangngochoainam/gopkg/loghelper"

loghelper.InitZapLogger("info", "my-service") // debug, info, warn or error

loghelper.Logger.Info("service started")

// Attach trace ID from context into every log line
log := loghelper.Logger.WithContext(ctx)
log.Info("handling request")
```

## Loading config

A service declares one struct. `confighelper.Load` fills it from the embedded YAML defaults, then from environment variables (and `.env` if present), and checks the `validate` tags ([go-playground/validator](https://github.com/go-playground/validator)).

```go
type Config struct {
	LogLevel string `mapstructure:"log_level" validate:"oneof=debug info warn error"`
	Database struct {
		Host     string              `mapstructure:"host" validate:"required"`
		Password confighelper.Secret `mapstructure:"password" validate:"required"`
	} `mapstructure:"database"`
}

cfg := &Config{}
if err := confighelper.Load(cfg, []byte("log_level: info\n")); err != nil {
	log.Fatal(err)
}
```

An invalid config reports every bad key by env var name, never its value:

```
invalid config:
  - DATABASE__HOST: required
  - DATABASE__PASSWORD: required
```

- Use `confighelper.Secret` for every secret. It prints `***` through `fmt`, JSON and zap; call `.Reveal()` only where the value is handed to a client library.
- Never put a secret in the YAML defaults. Leave addresses and credentials out too and mark them `required`, so a missing value stops the service instead of silently pointing at the wrong place.
- The `port` tag needs an unsigned integer field; it panics on a string.
