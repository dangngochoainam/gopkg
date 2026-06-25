## Why

Microservices in this ecosystem need MongoDB access, but there is no shared helper for it. Without one, each service reimplements connection setup, pooling, and timeout configuration independently — with inconsistent defaults and no production-grade URI support (replica sets, Atlas SRV records).

## What Changes

- Add new package `mongodbhelper` following the existing `*helper` naming convention
- Constructor `NewMongoDBHelper` accepts a URI string and functional options, returns `*mongo.Client`
- Options cover connection pool, timeouts, read preference, write concern, and TLS
- Sensible production defaults out of the box (pool sizes, connect/server/socket timeouts)
- Verify connectivity via `Ping` before returning from constructor

## Non-goals

- No wrapper type or ORM layer — returns `*mongo.Client` directly (callers navigate to database/collection themselves)
- No auto-reconnect goroutine — the MongoDB driver handles topology monitoring and reconnection natively via SDAM
- No query builder, repository interface, or BSON helpers
- No support for embedded/in-process MongoDB for testing

## Capabilities

### New Capabilities
- `mongodb-connection`: Establish and configure a production-ready MongoDB client connection using URI-first config with functional options for pool, timeouts, read preference, write concern, and TLS

### Modified Capabilities

None.

## Impact

- **New directory**: `mongodbhelper/` with `mongodb.go` and `options.go`
- **New dependency**: `go.mongodb.org/mongo-driver/v2 v2.7.0` added to `go.mod`
- **No changes** to existing packages
- **Consuming services** import `github.com/dangngochoainam/gopkg/mongodbhelper`
- **Optional dependency** on `loghelper` (zap logger) for internal connection logging, consistent with `rabbitmqhelper`
