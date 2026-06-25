## Context

The gopkg library provides shared infrastructure helpers for Go microservices. All existing helpers follow one of two patterns: constructor + functional options returning a driver-native type (e.g., `gormhelper` → `*gorm.DB`, `redisclienthelper` → `*redis.Client`), or constructor returning an internal interface (e.g., `httpclienthelper` → `HttpClient`).

MongoDB connections in production environments span a wide range of topologies: single-node (development), replica sets, sharded clusters, and Atlas managed clusters. Each topology has distinct connection string requirements that cannot be fully expressed through individual host/port struct fields.

Driver: `go.mongodb.org/mongo-driver/v2 v2.7.0`

## Goals / Non-Goals

**Goals:**
- Provide a single constructor that works for all MongoDB topologies (single, replica set, Atlas)
- Match the existing functional options pattern used across gopkg
- Apply production-safe defaults for pool size, timeouts, write concern
- Verify connectivity at construction time via Ping

**Non-Goals:**
- No wrapper type, ORM, or query builder
- No auto-reconnect goroutine (driver's SDAM handles topology changes)
- No BSON helpers or collection shortcuts
- No embedded MongoDB for testing

## Decisions

### 1. URI as primary config, no struct-based config

**Decision:** Constructor accepts a URI string as the required parameter, not a `Config` struct.

```go
func NewMongoDBHelper(uri string, opts ...MongoDBHelperOption) (*mongo.Client, error)
```

**Rationale:** MongoDB connection strings carry information that cannot be modeled by simple host/port/user/pass fields: replica set names (`replicaSet=rs0`), multiple seed hosts, Atlas SRV (`mongodb+srv://`), and driver-level parameters (e.g., `authSource`, `authMechanism`, `tlsCAFile`). Forcing a struct config would either need to duplicate all these fields or silently drop important settings. URI is the standard MongoDB convention — all official tooling, documentation, and cloud providers (Atlas, DocumentDB) use it. Local dev is equally simple: `mongodb://localhost:27017`.

**Alternative considered:** Struct-based config like `gormhelper`. Rejected because it cannot express replica set seed lists or SRV records without special-casing.

---

### 2. Return `*mongo.Client` directly (no interface wrapper)

**Decision:** Return `*mongo.Client` from `go.mongodb.org/mongo-driver/v2/mongo`, not an internal interface.

**Rationale:** Consistent with `gormhelper` (returns `*gorm.DB`) and `redisclienthelper` (returns `*redis.Client`). The driver's `*mongo.Client` is already a stable, well-tested interface surface. Wrapping it would add indirection with no testability benefit — callers mock at the repository layer, not the client layer.

**Alternative considered:** An internal `MongoClient` interface with `Database()` and `Disconnect()` methods. Rejected — adds complexity with minimal gain; consumers implement their own repository interfaces anyway.

---

### 3. Write concern default: `majority`

**Decision:** Default write concern is `w:majority` (overridable via `WithWriteConcern`).

**Rationale:** In replica set and Atlas environments, `w:1` acknowledges only the primary and can result in data loss if the primary crashes before the write is replicated. `w:majority` is the safer production default and matches MongoDB Atlas's own recommendation. Single-node development setups still function correctly with `w:majority` — it just resolves immediately since there are no secondaries.

**Alternative considered:** Keep driver default (`w:1`). Rejected — too easy to ship with an unsafe default and not notice until a failover event.

---

### 4. Timeout model: explicit `connectTimeout` + `serverSelectionTimeout`

**Decision:** Expose two timeouts as options:
- `connectTimeout` (default: `10s`) — time to establish a TCP connection
- `serverSelectionTimeout` (default: `30s`) — time the driver will wait to find a suitable server in the topology

The v2 driver also supports a unified `Timeout` field; this is not exposed as a default but can be added as `WithTimeout` if needed.

**Rationale:** These two are the most impactful at startup (i.e., they affect the Ping in the constructor). Per-operation timeouts are better handled by callers via context deadlines.

---

### 5. No interface definition for the package

**Decision:** `mongodbhelper` does not define its own interface type.

**Rationale:** The package's surface is a single constructor function. There is no behavior to abstract behind an interface at this layer — only configuration. This differs from `httpclienthelper` (which wraps complex retry logic and benefits from an interface for testing) and `objectstoragehelper` (which wraps multiple operations). Consuming services define their own repository interfaces that accept `*mongo.Database` or `*mongo.Collection`, enabling testability without a package-level interface.

---

## Package Structure

```
mongodbhelper/
├── mongodb.go    ← NewMongoDBHelper, buildClientOptions
└── options.go    ← MongoDBHelperOption type, mongoDBHelperOptions struct, With* funcs
```

**`mongodb.go` outline:**
```go
package mongodbhelper

import (
    "context"
    "fmt"

    "go.mongodb.org/mongo-driver/v2/mongo"
    "go.mongodb.org/mongo-driver/v2/mongo/options"
    "go.mongodb.org/mongo-driver/v2/mongo/readpref"
)

func NewMongoDBHelper(uri string, opts ...MongoDBHelperOption) (*mongo.Client, error) {
    o := defaultOptions()
    for _, opt := range opts {
        opt(o)
    }
    clientOpts := buildClientOptions(uri, o)
    client, err := mongo.Connect(clientOpts)
    if err != nil {
        return nil, fmt.Errorf("mongodbhelper: connect: %w", err)
    }
    ctx, cancel := context.WithTimeout(context.Background(), o.connectTimeout)
    defer cancel()
    if err := client.Ping(ctx, readpref.Primary()); err != nil {
        _ = client.Disconnect(context.Background())
        return nil, fmt.Errorf("mongodbhelper: ping: %w", err)
    }
    return client, nil
}
```

**`options.go` outline:**
```go
package mongodbhelper

import (
    "crypto/tls"
    "time"

    "go.mongodb.org/mongo-driver/v2/mongo/readpref"
    "go.mongodb.org/mongo-driver/v2/mongo/writeconcern"
)

type MongoDBHelperOption func(*mongoDBHelperOptions)

type mongoDBHelperOptions struct {
    maxPoolSize            uint64
    minPoolSize            uint64
    maxConnIdleTime        time.Duration
    connectTimeout         time.Duration
    serverSelectionTimeout time.Duration
    readPreference         *readpref.ReadPreference
    writeConcern           *writeconcern.WriteConcern
    tlsConfig              *tls.Config
}

func defaultOptions() *mongoDBHelperOptions {
    return &mongoDBHelperOptions{
        maxPoolSize:            100,
        minPoolSize:            5,
        maxConnIdleTime:        10 * time.Minute,
        connectTimeout:         10 * time.Second,
        serverSelectionTimeout: 30 * time.Second,
        readPreference:         readpref.Primary(),
        writeConcern:           writeconcern.Majority(),
    }
}

// With* functions: WithMaxPoolSize, WithMinPoolSize, WithMaxConnIdleTime,
// WithConnectTimeout, WithServerSelectionTimeout,
// WithReadPreference, WithWriteConcern, WithTLSConfig
```

---

## Risks / Trade-offs

- **`w:majority` latency** → Majority writes have slightly higher latency than `w:1` in replica sets. Callers can override via `WithWriteConcern` if they need lower latency for non-critical writes.
- **URI secrets in logs** → Callers must sanitize URI strings before logging; the helper does not log the URI.
- **Ping on connect is blocking** → Adds startup latency proportional to `connectTimeout`. This is intentional — a helper that returns a non-functional client is worse than one that fails fast.
- **No disconnect lifecycle** → The helper does not manage shutdown. Callers must call `client.Disconnect(ctx)` on shutdown (e.g., via `defer` or a shutdown hook).

## Open Questions

- Should `WithTimeout` (v2 unified operation timeout) be exposed? Currently omitted — callers use context deadlines instead.
- Is zap logger integration needed (like `rabbitmqhelper`)? Not included in initial scope; can be added as `WithLogger` option later without breaking changes.
