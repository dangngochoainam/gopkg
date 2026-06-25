package mongodbhelper

import (
	"go.mongodb.org/mongo-driver/v2/mongo"
)

type MongoDBHelper interface {
	GetClient() *mongo.Client
	GetDb() *mongo.Database
	GetCollection(collectionName string) *mongo.Collection
}

type mongoDBHelper struct {
	client *mongo.Client
	opts   *mongoDBHelperOptions
}

func (h *mongoDBHelper) GetClient() *mongo.Client {
	return h.client
}

func (h *mongoDBHelper) GetDb() *mongo.Database {
	return h.client.Database(h.opts.database)
}

func (h *mongoDBHelper) GetCollection(collectionName string) *mongo.Collection {
	return h.GetDb().Collection(collectionName)
}
