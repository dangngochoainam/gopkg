# Spec: mongodb-connection

## Purpose

Defines the behaviour of the `mongodbhelper` package, which constructs and configures a `*mongo.Client` from a URI with production-safe defaults and functional options.

---

## Requirements

### Requirement: URI-based client construction
`NewMongoDBHelper` SHALL accept a non-empty URI string as its first argument and return a `*mongo.Client` and an error.

#### Scenario: Valid URI succeeds
- **WHEN** a syntactically valid URI is provided (e.g., `mongodb://localhost:27017`)
- **THEN** the constructor returns a non-nil `*mongo.Client` and a nil error

#### Scenario: Empty URI fails
- **WHEN** an empty string is passed as the URI
- **THEN** the constructor returns a nil client and a non-nil error

#### Scenario: Invalid URI fails
- **WHEN** a syntactically invalid URI is passed (e.g., `not-a-uri`)
- **THEN** the constructor returns a nil client and a non-nil error

---

### Requirement: Functional options configuration
The package SHALL expose a `MongoDBHelperOption` type and `With*` functions for all tunable parameters. Options SHALL be applied on top of defaults.

#### Scenario: No options uses defaults
- **WHEN** the constructor is called with only a URI and no options
- **THEN** all internal settings use the documented default values

#### Scenario: WithMaxPoolSize overrides default
- **WHEN** `WithMaxPoolSize(n)` is provided
- **THEN** the client connection pool maximum is set to n

#### Scenario: WithMinPoolSize overrides default
- **WHEN** `WithMinPoolSize(n)` is provided
- **THEN** the client connection pool minimum is set to n

#### Scenario: WithConnectTimeout overrides default
- **WHEN** `WithConnectTimeout(d)` is provided
- **THEN** the TCP connect timeout is set to d

#### Scenario: WithServerSelectionTimeout overrides default
- **WHEN** `WithServerSelectionTimeout(d)` is provided
- **THEN** the server selection timeout is set to d

---

### Requirement: Production-safe defaults
The constructor SHALL apply the following defaults when no options override them: maxPoolSize=100, minPoolSize=5, maxConnIdleTime=10m, connectTimeout=10s, serverSelectionTimeout=30s, writeConcern=majority, readPreference=primary.

#### Scenario: Default pool and timeout values
- **WHEN** the constructor is called with a URI only
- **THEN** the underlying client options reflect maxPoolSize=100, minPoolSize=5, maxConnIdleTime=10m, connectTimeout=10s, serverSelectionTimeout=30s

---

### Requirement: Write concern configuration
The package SHALL default to `w:majority` write concern and allow override via `WithWriteConcern`.

#### Scenario: Default write concern is majority
- **WHEN** no write concern option is provided
- **THEN** the client write concern is majority

#### Scenario: WithWriteConcern overrides default
- **WHEN** `WithWriteConcern(wc)` is provided
- **THEN** the client write concern is set to wc

---

### Requirement: Read preference configuration
The package SHALL default to `primary` read preference and allow override via `WithReadPreference`.

#### Scenario: Default read preference is primary
- **WHEN** no read preference option is provided
- **THEN** the client read preference is primary

#### Scenario: WithReadPreference overrides default
- **WHEN** `WithReadPreference(rp)` is provided
- **THEN** the client read preference is set to rp

---

### Requirement: TLS configuration
The package SHALL allow optional TLS via `WithTLSConfig`. When not provided, TLS behavior is determined by the URI scheme.

#### Scenario: WithTLSConfig applies custom TLS
- **WHEN** `WithTLSConfig(cfg)` is provided
- **THEN** the client uses the given `*tls.Config`

#### Scenario: No TLS option defers to URI
- **WHEN** `WithTLSConfig` is not provided
- **THEN** TLS settings are governed by the URI scheme (e.g., `mongodb+srv://` enables TLS)

---

### Requirement: Connectivity verification on construction
The constructor SHALL ping the primary server before returning. If ping fails, the client SHALL be disconnected and a non-nil error returned.

#### Scenario: Unreachable server returns error
- **WHEN** the MongoDB server is unreachable or the Ping times out
- **THEN** the constructor returns a nil client and a non-nil error, and the underlying connection is cleaned up

#### Scenario: Reachable server returns client
- **WHEN** the MongoDB server is reachable and Ping succeeds
- **THEN** the constructor returns a non-nil `*mongo.Client` and a nil error

---

### Requirement: Error wrapping
All errors returned by the constructor SHALL be wrapped with a `"mongodbhelper: "` prefix to identify the source package.

#### Scenario: Connect error is prefixed
- **WHEN** the driver's connect step fails
- **THEN** the returned error message contains the substring `"mongodbhelper: connect:"`

#### Scenario: Ping error is prefixed
- **WHEN** the Ping step fails
- **THEN** the returned error message contains the substring `"mongodbhelper: ping:"`

---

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
