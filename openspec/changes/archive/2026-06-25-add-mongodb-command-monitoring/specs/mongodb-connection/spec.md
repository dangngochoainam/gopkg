## ADDED Requirements

### Requirement: Command-event monitoring log level
The package SHALL expose a `CommandMonitorLogLevel` type with three values — `off`, `error`, and `all` — and a `WithCommandMonitorLogLevel` option to set it. The level SHALL default to `off`. The consuming service derives the level from its own deploy environment and passes it in; the package SHALL NOT read environment variables itself.

#### Scenario: Default level is off
- **WHEN** the constructor is called without `WithCommandMonitorLogLevel`
- **THEN** no `CommandMonitor` is attached to the client and no command events are logged

#### Scenario: WithCommandMonitorLogLevel sets the level
- **WHEN** `WithCommandMonitorLogLevel(level)` is provided with a non-`off` level
- **THEN** a `CommandMonitor` is attached to the client options for that level

#### Scenario: Unknown level value is treated as off
- **WHEN** `WithCommandMonitorLogLevel` is given a value that is not one of the defined constants
- **THEN** no `CommandMonitor` is attached and the constructor still succeeds

---

### Requirement: Command-event logging via loghelper
When a non-`off` level is configured, the package SHALL attach a `CommandMonitor` that logs command events through `loghelper.Logger`, using `loghelper.Logger.WithContext(ctx)` so that the trace ID from the event context is included. Each log entry SHALL include structured fields for the command name and request ID; succeeded and failed entries SHALL also include the command duration, and failed entries SHALL include the failure detail.

#### Scenario: Level all logs started, succeeded, and failed events
- **WHEN** the level is `all` and the driver emits `CommandStarted`, `CommandSucceeded`, and `CommandFailed` events
- **THEN** the monitor logs the started and succeeded events at debug and the failed event at error, each with the command name and request ID; the started event SHALL also include the full BSON command string in a `command` field for developer inspection

#### Scenario: Level error logs only failed events
- **WHEN** the level is `error` and the driver emits command events
- **THEN** the monitor logs only `CommandFailed` events at error level, including command name, request ID, duration, and failure, and ignores started and succeeded events

#### Scenario: Trace ID is propagated
- **WHEN** a command event is logged and the event context carries a trace ID
- **THEN** the log entry includes that trace ID via `loghelper.Logger.WithContext`

---

### Requirement: Command monitoring is additive and non-breaking
Enabling command monitoring SHALL NOT change the constructor signature, defaults, or connection behavior. When the level is `off`, the construction path SHALL be identical to the behavior before this change.

#### Scenario: Existing callers are unaffected
- **WHEN** an existing caller constructs a client without the new option
- **THEN** the client options, defaults, ping behavior, and error wrapping are identical to before this change
