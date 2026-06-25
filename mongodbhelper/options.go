package mongodbhelper

import (
	"crypto/tls"
	"time"

	"go.mongodb.org/mongo-driver/v2/mongo/readpref"
	"go.mongodb.org/mongo-driver/v2/mongo/writeconcern"
)

type CommandMonitorLogLevel string

const (
	CommandMonitorOff   CommandMonitorLogLevel = "off"
	CommandMonitorError CommandMonitorLogLevel = "error"
	CommandMonitorAll   CommandMonitorLogLevel = "all"
)

type MongoDBHelperOption func(*mongoDBHelperOptions)

type mongoDBHelperOptions struct {
	maxPoolSize            uint64
	minPoolSize            uint64
	maxConnIdleTime        time.Duration
	connectTimeout         time.Duration
	serverSelectionTimeout time.Duration
	readPreference         *readpref.ReadPref
	writeConcern           *writeconcern.WriteConcern
	tlsConfig              *tls.Config
	commandMonitorLogLevel CommandMonitorLogLevel
	database               string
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
		commandMonitorLogLevel: CommandMonitorOff,
	}
}

func WithMaxPoolSize(n uint64) MongoDBHelperOption {
	return func(o *mongoDBHelperOptions) {
		o.maxPoolSize = n
	}
}

func WithMinPoolSize(n uint64) MongoDBHelperOption {
	return func(o *mongoDBHelperOptions) {
		o.minPoolSize = n
	}
}

func WithMaxConnIdleTime(d time.Duration) MongoDBHelperOption {
	return func(o *mongoDBHelperOptions) {
		o.maxConnIdleTime = d
	}
}

func WithConnectTimeout(d time.Duration) MongoDBHelperOption {
	return func(o *mongoDBHelperOptions) {
		o.connectTimeout = d
	}
}

func WithServerSelectionTimeout(d time.Duration) MongoDBHelperOption {
	return func(o *mongoDBHelperOptions) {
		o.serverSelectionTimeout = d
	}
}

func WithReadPreference(rp *readpref.ReadPref) MongoDBHelperOption {
	return func(o *mongoDBHelperOptions) {
		o.readPreference = rp
	}
}

func WithWriteConcern(wc *writeconcern.WriteConcern) MongoDBHelperOption {
	return func(o *mongoDBHelperOptions) {
		o.writeConcern = wc
	}
}

func WithTLSConfig(cfg *tls.Config) MongoDBHelperOption {
	return func(o *mongoDBHelperOptions) {
		o.tlsConfig = cfg
	}
}

func WithCommandMonitorLogLevel(level CommandMonitorLogLevel) MongoDBHelperOption {
	return func(o *mongoDBHelperOptions) {
		o.commandMonitorLogLevel = level
	}
}

func WithDatabase(name string) MongoDBHelperOption {
	return func(o *mongoDBHelperOptions) {
		o.database = name
	}
}
