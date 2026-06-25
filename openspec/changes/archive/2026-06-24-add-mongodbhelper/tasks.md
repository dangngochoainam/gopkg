## 1. Dependency Setup

- [x] 1.1 Add `go.mongodb.org/mongo-driver/v2 v2.7.0` to go.mod via `go get go.mongodb.org/mongo-driver/v2@v2.7.0`
- [x] 1.2 Run `go mod tidy` to sync go.sum

## 2. Package Scaffold

- [x] 2.1 Create `mongodbhelper/` directory
- [x] 2.2 Create `mongodbhelper/options.go` with package declaration and imports placeholder
- [x] 2.3 Create `mongodbhelper/mongodb.go` with package declaration and imports placeholder

## 3. Options Implementation (`options.go`)

- [x] 3.1 Define `MongoDBHelperOption` type (`func(*mongoDBHelperOptions)`) and private `mongoDBHelperOptions` struct with fields: `maxPoolSize uint64`, `minPoolSize uint64`, `maxConnIdleTime time.Duration`, `connectTimeout time.Duration`, `serverSelectionTimeout time.Duration`, `readPreference *readpref.ReadPref`, `writeConcern *writeconcern.WriteConcern`, `tlsConfig *tls.Config`
- [x] 3.2 Implement `defaultOptions()` returning: maxPoolSize=100, minPoolSize=5, maxConnIdleTime=10m, connectTimeout=10s, serverSelectionTimeout=30s, writeConcern=majority, readPreference=primary
- [x] 3.3 Implement `WithMaxPoolSize(n uint64)`, `WithMinPoolSize(n uint64)`, `WithMaxConnIdleTime(d time.Duration)`
- [x] 3.4 Implement `WithConnectTimeout(d time.Duration)`, `WithServerSelectionTimeout(d time.Duration)`
- [x] 3.5 Implement `WithReadPreference(rp *readpref.ReadPref)`, `WithWriteConcern(wc *writeconcern.WriteConcern)`, `WithTLSConfig(cfg *tls.Config)`

## 4. Constructor Implementation (`mongodb.go`)

- [x] 4.1 Implement `buildClientOptions(uri string, o *mongoDBHelperOptions) *options.ClientOptions` — apply all fields from `mongoDBHelperOptions` onto `options.Client().ApplyURI(uri)`
- [x] 4.2 Implement `NewMongoDBHelper(uri string, opts ...MongoDBHelperOption) (*mongo.Client, error)` — apply options over defaults, guard against empty URI, call `mongo.Connect`
- [x] 4.3 Add Ping step: create a context bounded by `o.connectTimeout`, call `client.Ping(ctx, readpref.Primary())`; on failure call `client.Disconnect` and return wrapped error

## 5. Verification

- [x] 5.1 Run `go build ./mongodbhelper/...` — compiles with no errors
- [x] 5.2 Run `go build ./...` — no regressions in other packages
- [x] 5.3 Run `go vet ./mongodbhelper/...` — no issues reported
- [x] 5.4 Run `go test ./...` — all existing package tests pass
