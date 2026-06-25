## Context

`mongodbhelper.NewMongoDBHelper` currently returns a raw `*mongo.Client`. Callers must track the database name separately and call `client.Database(name).Collection(name)` inline everywhere. Every consuming service also re-implements the same error-mapping, transaction-wiring, and soft-delete logic. This is inconsistent with other helpers in the library (e.g., `gormhelper`, `redisclienthelper`) that return an interface wrapping their underlying client.

## Goals / Non-Goals

**Goals:**
- Introduce a `MongoDBHelper` interface exposing `GetClient`, `GetDb`, and `GetCollection`
- Add an internal struct `mongoDBHelper` that stores `*mongo.Client` + resolved options (including database name)
- Add `WithDatabase(name string)` option
- Update constructor to return `(MongoDBHelper, error)`
- Verify database existence at construction time when `WithDatabase` is set
- Define a `Document` constraint interface locally so consuming types declare their own collection and indexes without cross-project imports
- Provide a generic `Repository[T Document]` base with CRUD, soft-delete, and index management
- Provide a `TransactionManager` that wraps `GetClient().StartSession()`
- Translate MongoDB driver errors to `responsehelper` domain errors via `translateError`

**Non-Goals:**
- No query builder or aggregation pipeline helpers
- No changes to connection pool or TLS options
- No context propagation changes to existing option functions

## Decisions

### Interface defined before the concrete struct

The public surface is the interface. The struct is unexported. This matches the pattern used by every other helper in this library and lets consumers mock in tests.

```go
type MongoDBHelper interface {
    GetClient() *mongo.Client
    GetDb() *mongo.Database
    GetCollection(collectionName string) *mongo.Collection
}

type mongoDBHelper struct {
    client *mongo.Client
    opts   *mongoDBHelperOptions
}
```

`GetDb` returns `client.Database(opts.database)` directly. If `WithDatabase` was never called, `opts.database` is `""` — but this is safe because the db existence check at construction time only runs when `WithDatabase` is provided, so callers who omit it are explicitly opting out of database-level access.

`GetCollection` delegates to `GetDb()` rather than duplicating the `client.Database(...)` call, keeping the database resolution in one place.

### `GetDb() *mongo.Database` — no error return

Since database existence is validated at construction (when `WithDatabase` is set), `GetDb()` at call time is guaranteed to refer to a valid, pre-verified database name. Returning an error from a method that cannot meaningfully fail at runtime adds noise for callers. The responsibility for correct configuration sits at construction, not at each accessor call.

**Alternative considered**: `GetDb() (*mongo.Database, error)` returning an error when no database is configured — rejected because it moves a construction-time concern into every call site.

### `GetDb` vs `GetDb(name string)`

`GetDb()` (no argument) was chosen because the database name is part of configuration (set once at construction). Passing it again at call time would duplicate state. `GetCollection` takes `collectionName` because collection selection is a per-operation concern.

**Alternative considered**: `GetDb(name string)` — rejected because it bypasses the option-driven configuration pattern.

### Constructor return type change (`*mongo.Client` → `MongoDBHelper`) is BREAKING

Consumers must update. There is no deprecation path because the old return type is `*mongo.Client` (a concrete pointer), and wrapping it silently would hide the change.

### `Document` interface defined locally, not imported

The original implementation imported `github.com/dangngochoainam/pharmacy-ecommerce/mongodb/models` for its `Document` interface. This creates a cross-project dependency that violates gopkg's standalone library contract. Instead, a minimal `Document` interface is declared in this package:

```go
type Document interface {
    CollectionName() string
    IndexModels() []mongo.IndexModel
}
```

Consuming projects implement this on their own model types. This is the standard Go approach to dependency inversion.

### Generic `Repository[T Document]` as an embeddable base

Rather than per-collection boilerplate, a single generic base handles the common operations. Concrete repositories embed `*Repository[T]` and call `Repository.Collection()` for custom queries. The `IndexEnsurer` interface is a separate concern so the startup wiring only depends on the interface, not the concrete type.

### `TransactionManager` wraps `GetClient().StartSession()`

The transaction manager holds a `MongoDBHelper` (not `*mongo.Client`) so it is testable via the interface. `WithTransaction` handles retry on transient errors — callers pass an idempotent `fn`.

### `translateError` centralises error mapping

All repository methods pass errors through `translateError` before returning. This maps `mongo.ErrNoDocuments` → `responsehelper.ErrNotFound` and duplicate-key errors → `responsehelper.ErrConflict`, so the API layer gets consistent domain errors without per-call type assertions.

## Risks / Trade-offs

- **BREAKING change** for all existing consumers of `NewMongoDBHelper` → Mitigation: document in CHANGELOG; bump module version if semantic versioning is enforced.
- `GetDb()` with empty database name returns `client.Database("")` silently — callers who omit `WithDatabase` and then call `GetDb()` or `GetCollection()` will operate on the default (empty-name) database. This is intentional: the construction-time check only applies when `WithDatabase` is used.
- `fn` passed to `TransactionManager.Do` may execute more than once (WithTransaction retries) — callers must ensure `fn` is idempotent and contains only database operations.

## Migration Plan

1. Update `options.go`: add `database string` field; add `WithDatabase` option func.
2. Add `helper.go`: define `MongoDBHelper` interface and `mongoDBHelper` struct; `GetCollection` reuses `GetDb`.
3. Update `mongodb.go`: change return type to `(MongoDBHelper, error)`; add db existence check after ping; return `&mongoDBHelper{client, opts}`.
4. Add `repository.go`: define `Document` interface, `IndexEnsurer`, generic `Repository[T Document]`, and `withNotDeleted` helper.
5. Add `errors.go`: define `translateError` mapping driver errors to `responsehelper` domain errors.
6. Add `transaction.go`: define `TransactionManager` interface and `transactionManager` implementation.

Rollback: revert files; no schema or data migration needed.
