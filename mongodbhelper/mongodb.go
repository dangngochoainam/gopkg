package mongodbhelper

import (
	"context"
	"fmt"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
	"go.mongodb.org/mongo-driver/v2/mongo/readpref"
)

func NewMongoDBHelper(uri string, opts ...MongoDBHelperOption) (MongoDBHelper, error) {
	if uri == "" {
		return nil, fmt.Errorf("mongodbhelper: connect: uri must not be empty")
	}

	o := defaultOptions()
	for _, opt := range opts {
		opt(o)
	}

	client, err := mongo.Connect(buildClientOptions(uri, o))
	if err != nil {
		return nil, fmt.Errorf("mongodbhelper: connect: %w", err)
	}

	ctx, cancel := context.WithTimeout(context.Background(), o.connectTimeout)
	defer cancel()

	err = client.Ping(ctx, readpref.Primary())
	if err != nil {
		_ = client.Disconnect(context.Background())
		return nil, fmt.Errorf("mongodbhelper: ping: %w", err)
	}

	if o.database != "" {
		names, err := client.ListDatabaseNames(ctx, bson.D{{Key: "name", Value: o.database}})
		if err != nil {
			_ = client.Disconnect(context.Background())
			return nil, fmt.Errorf("mongodbhelper: list databases: %w", err)
		}
		if len(names) == 0 {
			_ = client.Disconnect(context.Background())
			return nil, fmt.Errorf("mongodbhelper: database %q does not exist", o.database)
		}
	}

	return &mongoDBHelper{client: client, opts: o}, nil
}

func buildClientOptions(uri string, o *mongoDBHelperOptions) *options.ClientOptions {
	clientOpts := options.Client().
		ApplyURI(uri).
		SetMaxPoolSize(o.maxPoolSize).
		SetMinPoolSize(o.minPoolSize).
		SetMaxConnIdleTime(o.maxConnIdleTime).
		SetConnectTimeout(o.connectTimeout).
		SetServerSelectionTimeout(o.serverSelectionTimeout).
		SetReadPreference(o.readPreference).
		SetWriteConcern(o.writeConcern)

	if o.tlsConfig != nil {
		clientOpts.SetTLSConfig(o.tlsConfig)
	}

	if m := newCommandMonitor(o.commandMonitorLogLevel); m != nil {
		clientOpts.SetMonitor(m)
	}

	return clientOpts
}
