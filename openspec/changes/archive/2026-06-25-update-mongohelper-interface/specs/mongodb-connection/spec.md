## MODIFIED Requirements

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

## ADDED Requirements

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

### Requirement: Internal struct is unexported
The concrete implementation SHALL be an unexported struct (`mongoDBHelper`). External code SHALL interact only through the `MongoDBHelper` interface.

#### Scenario: Constructor return type is the interface
- **WHEN** `NewMongoDBHelper` is called with valid arguments
- **THEN** the return type SHALL be `MongoDBHelper`, not `*mongoDBHelper` or `*mongo.Client`

### Requirement: WithDatabase option sets the target database name
The package SHALL expose `WithDatabase(name string) MongoDBHelperOption` to configure the database name used by `GetDb` and `GetCollection`.

#### Scenario: WithDatabase is applied to the helper
- **WHEN** `WithDatabase("analytics")` is passed to the constructor
- **THEN** `GetDb()` SHALL return a `*mongo.Database` with name `"analytics"`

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

### Requirement: Document constraint interface
The package SHALL define a `Document` interface as the generic constraint for repository documents:
- `CollectionName() string` — returns the MongoDB collection name for this document type
- `IndexModels() []mongo.IndexModel` — returns the index declarations for this document type

#### Scenario: Concrete type satisfies Document
- **WHEN** a consuming type implements `CollectionName()` and `IndexModels()`
- **THEN** it SHALL be usable as the type parameter `T` in `Repository[T]`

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

### Requirement: IndexEnsurer interface
The package SHALL define `IndexEnsurer` as a single-method interface:
- `EnsureIndexes(ctx context.Context) error`

#### Scenario: Repository satisfies IndexEnsurer
- **WHEN** a `*Repository[T]` is assigned to an `IndexEnsurer` variable
- **THEN** it SHALL compile without error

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
