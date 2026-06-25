## Why

Services using `mongodbhelper` have no visibility into the MongoDB commands the driver issues, so diagnosing slow or failing queries in production requires guesswork or external tooling. The MongoDB Go driver exposes a `CommandMonitor` hook, but `mongodbhelper` does not wire it up. We want opt-in command-event logging whose verbosity is controlled by a single deploy-time setting, so the same binary can run quiet in production and verbose in development.

## What Changes

- Add an opt-in command monitor to `mongodbhelper` that subscribes to the driver's `CommandStarted`, `CommandSucceeded`, and `CommandFailed` events.
- Add a `WithCommandMonitorLogLevel` functional option that accepts a dedicated log-level value. The consuming service derives this value from its own deploy environment and passes it in; `mongodbhelper` stays environment-agnostic.
- Define a `CommandMonitorLogLevel` type with three values: `off` (default, no monitor attached — no behavior change), `error` (log failed commands only), and `all` (log started + succeeded + failed).
- Emit structured command-event logs through the existing `loghelper` (zap) logger, propagating trace IDs via `loghelper.Logger.WithContext`.
- No change to existing constructor signature or defaults: when the option is absent, behavior is identical to today.

## Capabilities

### New Capabilities
<!-- None — this extends an existing capability. -->

### Modified Capabilities
- `mongodb-connection`: add a requirement for opt-in, env-controlled command-event monitoring and logging via `loghelper`.

## Impact

- **Code**: `mongodbhelper/options.go` (new option + level type + default), `mongodbhelper/mongodb.go` (attach monitor when level != off), new `mongodbhelper/monitor.go` (CommandMonitor construction + log callbacks).
- **Dependencies**: `mongodbhelper` gains a dependency on `loghelper` (and transitively `commonhelper`, `zap`).
- **APIs**: additive only — new exported `CommandMonitorLogLevel` type, constants, and `WithCommandMonitorLogLevel` option. No breaking changes.
- **Runtime**: logging only runs when a non-`off` level is configured; default path is unchanged. Callers must initialize `loghelper` (`InitZapLogger`) for logs to appear.
