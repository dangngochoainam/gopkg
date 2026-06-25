## ADDED Requirements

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
