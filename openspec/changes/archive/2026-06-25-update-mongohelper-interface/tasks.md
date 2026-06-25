## 1. Options

- [x] 1.1 Add `database string` field to `mongoDBHelperOptions` in `options.go`
- [x] 1.2 Add `WithDatabase(name string) MongoDBHelperOption` function in `options.go`

## 2. Interface and Struct

- [x] 2.1 Define `MongoDBHelper` interface (`GetClient() *mongo.Client`, `GetDb() *mongo.Database`, `GetCollection(string) *mongo.Collection`) in a new `helper.go` file
- [x] 2.2 Define unexported `mongoDBHelper` struct with `client *mongo.Client` and `opts *mongoDBHelperOptions` fields
- [x] 2.3 Implement `GetClient() *mongo.Client` on `mongoDBHelper`
- [x] 2.4 Implement `GetDb() *mongo.Database` on `mongoDBHelper` — return `client.Database(opts.database)`
- [x] 2.5 Implement `GetCollection(collectionName string) *mongo.Collection` on `mongoDBHelper` — delegate to `h.GetDb().Collection(collectionName)`

## 3. Constructor Update

- [x] 3.1 Change `NewMongoDBHelper` return type from `(*mongo.Client, error)` to `(MongoDBHelper, error)` in `mongodb.go`
- [x] 3.2 After ping, if `opts.database != ""`, call `client.ListDatabaseNames(ctx, bson.D{{Key: "name", Value: opts.database}})` and check the result is non-empty; on failure disconnect and return an error
- [x] 3.3 Return `&mongoDBHelper{client: client, opts: o}` on success instead of bare `client`

## 4. Repository

- [x] 4.1 Define `Document` interface (`CollectionName() string`, `IndexModels() []mongo.IndexModel`) in `repository.go`
- [x] 4.2 Define `IndexEnsurer` interface (`EnsureIndexes(ctx) error`) in `repository.go`
- [x] 4.3 Define `Repository[T Document]` struct with `collection *mongo.Collection` field
- [x] 4.4 Implement `NewRepository[T Document](h MongoDBHelper) *Repository[T]` — resolves collection via `h.GetCollection(doc.CollectionName())`
- [x] 4.5 Implement `InsertOne`, `InsertMany` (no-op on empty slice), `FindByID`, `FindOne`, `Find`, `UpdateByID`, `SoftDeleteByID`, `EnsureIndexes`, `Collection`
- [x] 4.6 All read operations append `{deleted_at: null}` via `withNotDeleted`
- [x] 4.7 `SoftDeleteByID` sets `deleted_at` and `updated_at` to current UTC time via `UpdateByID`

## 5. Error Translation

- [x] 5.1 Define `translateError` in `errors.go`: map `mongo.ErrNoDocuments` → `responsehelper.ErrNotFound`, duplicate-key → `responsehelper.ErrConflict`, pass others through
- [x] 5.2 All repository methods pass their error through `translateError` before returning

## 6. Transaction Manager

- [x] 6.1 Define `TransactionManager` interface (`Do(ctx, fn) error`) in `transaction.go`
- [x] 6.2 Define unexported `transactionManager` struct holding `MongoDBHelper`
- [x] 6.3 Implement `NewTransactionManager(MongoDBHelper) TransactionManager`
- [x] 6.4 Implement `Do`: start session, defer `EndSession`, run `WithTransaction` with majority write/read concern

## 7. Verification

- [x] 7.1 Run `go build ./...` — no compilation errors
- [x] 7.2 Run `go test ./mongodbhelper/...` — all tests pass
