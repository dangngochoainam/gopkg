## Why

`NewMongoDBHelper` currently returns a raw `*mongo.Client`, forcing callers to manage database name lookups, collection access, error mapping, and transaction wiring themselves. Wrapping the client in a typed interface and providing a generic base repository eliminates this boilerplate across all consuming services.

## What Changes

- Add `WithDatabase(name string)` option to `mongoDBHelperOptions`
- Introduce a public `MongoDBHelper` interface with `GetClient`, `GetDb`, and `GetCollection`
- Add an unexported `mongoDBHelper` struct implementing the interface, storing the client and resolved options
- Update `NewMongoDBHelper` to return `(MongoDBHelper, error)` instead of `(*mongo.Client, error)` — **BREAKING**
- After a successful ping, verify the configured database name exists on the server; fail construction if it does not
- Add a local `Document` constraint interface (`CollectionName`, `IndexModels`) so consuming types declare their own collection and indexes without importing an external models package
- Add a generic `Repository[T Document]` base with CRUD, soft-delete, and index management, built on `MongoDBHelper`
- Add `IndexEnsurer` interface for startup index registration
- Add `TransactionManager` interface and implementation wrapping `MongoDBHelper.GetClient()`
- Add `translateError` mapping MongoDB driver errors to `responsehelper` domain errors

## Capabilities

### New Capabilities

_(none — all changes extend the existing mongodb-connection capability)_

### Modified Capabilities

- `mongodb-connection`: Constructor returns `MongoDBHelper` interface instead of `*mongo.Client`; adds `WithDatabase` option; adds `MongoDBHelper` interface with `GetClient`, `GetDb() *mongo.Database`, and `GetCollection` (which reuses `GetDb` internally); validates database existence at construction time; adds generic repository, transaction manager, and error translation

## Impact

- **`mongodbhelper` package**: `mongodb.go`, `options.go` modified; `helper.go`, `repository.go`, `errors.go`, `transaction.go` added
- **Consumers**: Any service calling `NewMongoDBHelper` must update to use the interface; direct `*mongo.Client` usage must go through `GetClient()`; concrete repositories embed `*Repository[T]` and implement `Document`
- **New dependency**: `github.com/dangngochoainam/gopkg/responsehelper` (within the same module)

## Non-goals

- No connection pooling changes
- No context propagation changes to existing options
- No query builder or aggregation pipeline helpers
