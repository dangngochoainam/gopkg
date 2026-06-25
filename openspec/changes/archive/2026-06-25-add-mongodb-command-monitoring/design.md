## Context

`mongodbhelper.NewMongoDBHelper` builds a `*mongo.Client` from a URI plus functional options, but never sets the driver's `CommandMonitor`. Operators therefore have no command-level visibility into slow or failing queries. The MongoDB Go driver v2 (`go.mongodb.org/mongo-driver/v2`) provides `options.Client().SetMonitor(*event.CommandMonitor)`, where `event.CommandMonitor` holds three callbacks: `Started`, `Succeeded`, and `Failed`. The repo already has `loghelper` (a zap `SugaredLogger` with trace-id propagation via `WithContext`), which is the standard logging surface across gopkg.

The desired control is a single deploy-time setting that governs only the command monitor's verbosity, independent of the app-wide log level.

## Goals / Non-Goals

**Goals:**
- Opt-in command-event logging wired through the driver's `CommandMonitor`.
- A single, env-derived level (`off` / `error` / `all`) passed by the caller via a functional option.
- Structured logs through `loghelper` with trace-id propagation.
- Zero behavior change when the option is not used.

**Non-Goals:**
- Reading environment variables inside `mongodbhelper` (the caller owns env mapping, consistent with the library's env-agnostic design).
- Metrics/Prometheus instrumentation of commands (separate concern, separate helper).
- Per-command sampling or slow-query thresholds (can be a later change).
- Redacting command payloads beyond what the driver already does.

## Decisions

**Decision: Caller passes the level via a functional option, library stays env-agnostic.**
`WithCommandMonitorLogLevel(level CommandMonitorLogLevel)` is added to `options.go`, storing the level on `mongoDBHelperOptions` (default `off`). The consuming service reads its own deploy env and maps it to a level.
- *Alternative considered*: read an env var (e.g. `MONGO_MONITOR_LEVEL`) inside the package. Rejected — it couples a shared library to a specific env var name and breaks the existing functional-options convention where every tunable is a `With*`.

**Decision: A dedicated `CommandMonitorLogLevel` enum with three values.**
```go
type CommandMonitorLogLevel string

const (
    CommandMonitorOff   CommandMonitorLogLevel = "off"
    CommandMonitorError CommandMonitorLogLevel = "error" // failed commands only
    CommandMonitorAll   CommandMonitorLogLevel = "all"   // started + succeeded + failed
)
```
- *Alternative considered*: reuse `loghelper`'s `dev`/`prod` strings or zap levels. Rejected — the monitor's verbosity is conceptually independent of the app log level, and an explicit small enum is clearer at the call site. Unknown values fall back to `off`.

**Decision: Build the monitor in a new `monitor.go`, attach it in `buildClientOptions`.**
A `commandMonitor(level)` constructor returns `*event.CommandMonitor` (or `nil` for `off`/unknown). `buildClientOptions` calls `SetMonitor` only when the result is non-nil, keeping the default path untouched.
```go
// monitor.go
func newCommandMonitor(level CommandMonitorLogLevel) *event.CommandMonitor {
    switch level {
    case CommandMonitorAll:
        return &event.CommandMonitor{Started: logStarted, Succeeded: logSucceeded, Failed: logFailed}
    case CommandMonitorError:
        return &event.CommandMonitor{Failed: logFailed}
    default:
        return nil
    }
}
```
Callbacks log through `loghelper.Logger.WithContext(ctx)` with fields: `commandName`, `requestId`, and (for succeeded/failed) `durationMs` — the driver's `event.Duration` (a `time.Duration`) expressed in milliseconds — plus `failure` for failed. Started and succeeded events log at debug; failed events log at error.

**Decision: No interface introduced.**
`mongodbhelper` currently returns the concrete `*mongo.Client` (no interface), and the monitor is an internal detail. Adding command monitoring does not warrant a new interface; this matches the existing package shape.

## Risks / Trade-offs

- [`loghelper.Logger` not initialized by the caller] → `loghelper.Logger` is a non-nil zero-value logger by default; calls won't panic but produce no output until `InitZapLogger` runs. Document that callers must initialize `loghelper` for monitor logs to appear.
- [`all` level is high-volume in production] → default is `off`; `all` is intended for dev. Document the levels and recommend `error` (or `off`) for prod.
- [Logging overhead on hot path] → callbacks only run when a monitor is attached (non-`off`), so the default path has zero added cost. The `error` path only allocates on failures.
- [New cross-package dependency `mongodbhelper` → `loghelper`] → acceptable: `loghelper` is the shared logging surface and already used widely; the dependency is one-directional and minimal.

## Migration Plan

Additive change; no migration required. Existing callers keep working unchanged. To adopt: ensure `loghelper.InitZapLogger` is called at startup, then pass `WithCommandMonitorLogLevel(level)` where `level` is derived from the deploy environment. Rollback = remove the option.

## Open Questions

- None outstanding. Duration is logged in milliseconds (`durationMs`), and succeeded events log at `debug`.
