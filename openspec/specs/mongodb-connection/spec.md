# Spec: mongodb-connection

## Purpose

Defines the behaviour of the `mongodbhelper` package, which constructs and configures a `*mongo.Client` from a URI with production-safe defaults and functional options.

---

## Requirements

### Requirement: Constructor returns MongoDBHelper interface
`NewMongoDBHelper(uri string, opts ...MongoDBHelperOption)` SHALL return `(MongoDBHelper, error)` instead of `(*mongo.Client, error)`. All existing connection and ping behavior is unchanged. The returned value wraps the client together with the resolved options.

#### Scenario: Successful construction returns the interface
- **WHEN** a valid URI and options are provided
- **THEN** `NewMongoDBHelper` SHALL return a non-nil `MongoDBHelper` and a nil error

#### Scenario: Invalid URI returns an error
- **WHEN** an empty URI is provided
- **THEN** `NewMongoDBHelper` SHALL return a nil `MongoDBHelper` and a non-nil error

#### Scenario: Unreachable server returns an error
- **WHEN** the server cannot be pinged within the connect timeout
- **THEN** `NewMongoDBHelper` SHALL return a nil `MongoDBHelper` and a non-nil error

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

---

### Requirement: MongoDBHelper interface exposes typed accessors
The package SHALL define a public `MongoDBHelper` interface with three methods:
- `GetClient() *mongo.Client` — returns the underlying driver client
- `GetDb() *mongo.Database` — returns the database resolved from `WithDatabase`
- `GetCollection(collectionName string) *mongo.Collection` — returns a collection on the database returned by `GetDb`

#### Scenario: GetClient returns the connected client
- **WHEN** a caller invokes `GetClient()` on a successfully constructed helper
- **THEN** the returned value SHALL be a non-nil `*mongo.Client` that is already connected and pinged

#### Scenario: GetDb returns the configured database
- **WHEN** `WithDatabase("mydb")` was passed to the constructor and the caller invokes `GetDb()`
- **THEN** `GetDb()` SHALL return a `*mongo.Database` with name `"mydb"`

#### Scenario: GetCollection returns a collection on the configured database
- **WHEN** `WithDatabase("mydb")` was passed and the caller invokes `GetCollection("orders")`
- **THEN** the returned `*mongo.Collection` SHALL have database name `"mydb"` and collection name `"orders"`

#### Scenario: GetCollection delegates database resolution to GetDb
- **WHEN** `GetCollection(collectionName)` is called
- **THEN** the collection's database SHALL be the same instance returned by `GetDb()`

---

### Requirement: Internal struct is unexported
The concrete implementation SHALL be an unexported struct (`mongoDBHelper`). External code SHALL interact only through the `MongoDBHelper` interface.

#### Scenario: Constructor return type is the interface
- **WHEN** `NewMongoDBHelper` is called with valid arguments
- **THEN** the return type SHALL be `MongoDBHelper`, not `*mongoDBHelper` or `*mongo.Client`

---

### Requirement: WithDatabase option sets the target database name
The package SHALL expose `WithDatabase(name string) MongoDBHelperOption` to configure the database name used by `GetDb` and `GetCollection`.

#### Scenario: WithDatabase is applied to the helper
- **WHEN** `WithDatabase("analytics")` is passed to the constructor
- **THEN** `GetDb()` SHALL return a `*mongo.Database` with name `"analytics"`

---

### Requirement: Database existence is verified at construction time
After a successful ping, if `WithDatabase` was provided, `NewMongoDBHelper` SHALL verify the named database exists on the server using `ListDatabaseNames`. If the database is not found, the client SHALL be disconnected and the constructor SHALL return an error. If no `WithDatabase` option was provided, the check is skipped.

Note: MongoDB creates databases lazily; a database only appears in `ListDatabaseNames` once it contains at least one document. The check enforces that the database was previously provisioned.

#### Scenario: Configured database exists — construction succeeds
- **WHEN** `WithDatabase("mydb")` is passed and `"mydb"` appears in `ListDatabaseNames`
- **THEN** `NewMongoDBHelper` SHALL return a non-nil `MongoDBHelper` and a nil error

#### Scenario: Configured database does not exist — construction fails
- **WHEN** `WithDatabase("ghost")` is passed and `"ghost"` does not appear in `ListDatabaseNames`
- **THEN** `NewMongoDBHelper` SHALL disconnect the client and return a nil `MongoDBHelper` with a non-nil error containing the database name

#### Scenario: No database configured — existence check is skipped
- **WHEN** no `WithDatabase` option is passed
- **THEN** `NewMongoDBHelper` SHALL NOT perform a `ListDatabaseNames` call and SHALL proceed to return the helper normally

---

### Requirement: Document constraint interface
The package SHALL define a `Document` interface as the generic constraint for repository documents:
- `CollectionName() string` — returns the MongoDB collection name for this document type
- `IndexModels() []mongo.IndexModel` — returns the index declarations for this document type

#### Scenario: Concrete type satisfies Document
- **WHEN** a consuming type implements `CollectionName()` and `IndexModels()`
- **THEN** it SHALL be usable as the type parameter `T` in `Repository[T]`

---

### Requirement: Generic base repository
The package SHALL provide `Repository[T Document]` with the following methods, all operating on the collection resolved at construction via `MongoDBHelper.GetCollection(doc.CollectionName())`:
- `InsertOne(ctx, *T) error`
- `InsertMany(ctx, []*T) error`
- `FindByID(ctx, bson.ObjectID) (*T, error)`
- `FindOne(ctx, bson.D) (*T, error)`
- `Find(ctx, bson.D, ...options.Lister[options.FindOptions]) ([]*T, error)`
- `UpdateByID(ctx, bson.ObjectID, bson.D) error`
- `SoftDeleteByID(ctx, bson.ObjectID) error`
- `EnsureIndexes(ctx) error`
- `Collection() *mongo.Collection`

All read operations SHALL automatically append a `{deleted_at: null}` filter (soft-delete guard). `InsertMany` with an empty slice SHALL be a no-op.

#### Scenario: FindOne excludes soft-deleted documents
- **WHEN** `FindOne` is called with a filter matching a document where `deleted_at` is set
- **THEN** it SHALL return `ErrNotFound`

#### Scenario: SoftDeleteByID sets deleted_at and updated_at
- **WHEN** `SoftDeleteByID` is called with a valid ID
- **THEN** the document SHALL have `deleted_at` and `updated_at` set to the current UTC time

#### Scenario: EnsureIndexes is idempotent
- **WHEN** `EnsureIndexes` is called multiple times
- **THEN** it SHALL not return an error on subsequent calls for the same index definitions

#### Scenario: EnsureIndexes skips when no indexes declared
- **WHEN** `IndexModels()` returns an empty slice
- **THEN** `EnsureIndexes` SHALL return nil without calling the driver

---

### Requirement: IndexEnsurer interface
The package SHALL define `IndexEnsurer` as a single-method interface:
- `EnsureIndexes(ctx context.Context) error`

#### Scenario: Repository satisfies IndexEnsurer
- **WHEN** a `*Repository[T]` is assigned to an `IndexEnsurer` variable
- **THEN** it SHALL compile without error

---

### Requirement: Error translation
The package SHALL provide an internal `translateError` function that maps MongoDB driver errors to `responsehelper` domain errors before returning them to callers:
- `mongo.ErrNoDocuments` → `responsehelper.ErrNotFound`
- duplicate-key error → `responsehelper.ErrConflict`
- all other errors pass through unchanged

#### Scenario: FindOne on missing document returns ErrNotFound
- **WHEN** `FindOne` matches no documents
- **THEN** the returned error SHALL be `responsehelper.ErrNotFound`

#### Scenario: InsertOne on duplicate key returns ErrConflict
- **WHEN** `InsertOne` is called with a document that violates a unique index
- **THEN** the returned error SHALL be `responsehelper.ErrConflict`

---

### Requirement: Transaction manager
The package SHALL provide a `TransactionManager` interface with a single method `Do(ctx, fn) error` that executes `fn` inside a MongoDB session transaction using `WithTransaction`. The implementation SHALL:
- Start a session via `MongoDBHelper.GetClient().StartSession()`
- Use majority write concern and majority read concern
- End the session with `defer session.EndSession(ctx)`

Note: `fn` may be retried on transient errors; callers MUST ensure `fn` is idempotent and contains only database operations.

#### Scenario: Do commits on success
- **WHEN** `fn` returns nil
- **THEN** `Do` SHALL commit the transaction and return nil

#### Scenario: Do rolls back on error
- **WHEN** `fn` returns a non-nil error
- **THEN** `Do` SHALL abort the transaction and return the error
