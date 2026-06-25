## 1. Options & level type

- [x] 1.1 In `mongodbhelper/options.go`, add the `CommandMonitorLogLevel` string type and the `CommandMonitorOff`, `CommandMonitorError`, `CommandMonitorAll` constants.
- [x] 1.2 Add a `commandMonitorLogLevel` field to `mongoDBHelperOptions` and default it to `CommandMonitorOff` in `defaultOptions()`.
- [x] 1.3 Add the `WithCommandMonitorLogLevel(level CommandMonitorLogLevel) MongoDBHelperOption` function.

## 2. Command monitor

- [x] 2.1 Create `mongodbhelper/monitor.go` with `newCommandMonitor(level CommandMonitorLogLevel) *event.CommandMonitor` returning `nil` for `off`/unknown, `{Failed}` for `error`, and `{Started, Succeeded, Failed}` for `all`.
- [x] 2.2 Implement the `logStarted`, `logSucceeded`, and `logFailed` callbacks using `loghelper.Logger.WithContext(ctx)` with structured fields: `commandName`, `requestId`, plus `durationMs` (succeeded/failed) and `failure` (failed). Log started/succeeded at debug, failed at error.

## 3. Wire into construction

- [x] 3.1 In `mongodbhelper/mongodb.go`, in `buildClientOptions`, call `newCommandMonitor(o.commandMonitorLogLevel)` and apply `SetMonitor` only when the result is non-nil.

## 4. Tests

- [x] 4.1 Add a test asserting the default level is `off` and that `buildClientOptions` attaches no monitor by default (existing behavior unchanged).
- [x] 4.2 Add tests that `newCommandMonitor` returns `nil` for `off`/unknown, a monitor with only `Failed` set for `error`, and all three callbacks set for `all`.

## 5. Verify

- [x] 5.1 Run `go build ./...` and confirm it compiles.
- [x] 5.2 Run `go test ./...` and confirm all tests pass.
