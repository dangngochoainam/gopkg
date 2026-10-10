// Package mongodbhelper provides a generic, collection-bound base repository for
// MongoDB documents plus a transaction manager. Concrete repositories embed
// *Repository[T] to inherit CRUD, index management, and error translation, then
// add their own collection-specific queries.
package mongodbhelper

import (
	"context"
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

// Document is the constraint for documents managed by Repository. Concrete
// document types must declare their collection name and desired indexes.
type Document interface {
	CollectionName() string
	IndexModels() []mongo.IndexModel
}

// IndexEnsurer is implemented by every repository that declares indexes. The
// server runs EnsureIndexes for each at startup — the MongoDB analogue of a
// schema migration step.
type IndexEnsurer interface {
	EnsureIndexes(ctx context.Context) error
}

// Repository is a generic base repository bound to the collection of document T.
type Repository[T Document] struct {
	collection *mongo.Collection
}

// NewRepository resolves T's collection from the helper using the document's
// declared CollectionName.
func NewRepository[T Document](h MongoDBHelper) *Repository[T] {
	var doc T
	return &Repository[T]{collection: h.GetCollection(doc.CollectionName())}
}

// Collection exposes the underlying collection so embedding repositories can run
// custom queries (e.g. keyset pagination) while reusing the shared base.
func (r *Repository[T]) Collection() *mongo.Collection {
	return r.collection
}

// InsertOne inserts a single document. Callers populate the document's _id and
// audit timestamps before inserting.
func (r *Repository[T]) InsertOne(ctx context.Context, doc *T) error {
	_, err := r.collection.InsertOne(ctx, doc)
	return translateError(err)
}

// InsertMany inserts documents unordered for throughput.
func (r *Repository[T]) InsertMany(ctx context.Context, docs []*T) error {
	if len(docs) == 0 {
		return nil
	}
	_, err := r.collection.InsertMany(ctx, docs, options.InsertMany().SetOrdered(false))
	return translateError(err)
}

// FindByID returns the non-deleted document with the given _id.
func (r *Repository[T]) FindByID(ctx context.Context, id bson.ObjectID) (*T, error) {
	return r.FindOne(ctx, bson.D{{Key: "_id", Value: id}})
}

// FindOne returns the first non-deleted document matching filter.
func (r *Repository[T]) FindOne(ctx context.Context, filter bson.D) (*T, error) {
	out := new(T)
	if err := r.collection.FindOne(ctx, withNotDeleted(filter)).Decode(out); err != nil {
		return nil, translateError(err)
	}
	return out, nil
}

// Find returns all non-deleted documents matching filter.
func (r *Repository[T]) Find(ctx context.Context, filter bson.D, opts ...options.Lister[options.FindOptions]) ([]*T, error) {
	cur, err := r.collection.Find(ctx, withNotDeleted(filter), opts...)
	if err != nil {
		return nil, translateError(err)
	}
	defer func() { _ = cur.Close(ctx) }()

	var results []*T
	for cur.Next(ctx) {
		out := new(T)
		if err := cur.Decode(out); err != nil {
			return nil, translateError(err)
		}
		results = append(results, out)
	}
	if err := cur.Err(); err != nil {
		return nil, translateError(err)
	}
	return results, nil
}

// UpdateByID applies update to the document with the given _id.
func (r *Repository[T]) UpdateByID(ctx context.Context, id bson.ObjectID, update bson.D) error {
	_, err := r.collection.UpdateByID(ctx, id, update)
	return translateError(err)
}

// SoftDeleteByID marks the document deleted instead of removing it.
func (r *Repository[T]) SoftDeleteByID(ctx context.Context, id bson.ObjectID) error {
	now := time.Now().UTC()
	update := bson.D{{Key: "$set", Value: bson.D{
		{Key: "deleted_at", Value: now},
		{Key: "updated_at", Value: now},
	}}}
	return r.UpdateByID(ctx, id, update)
}

// EnsureIndexes idempotently creates the indexes declared by T.
func (r *Repository[T]) EnsureIndexes(ctx context.Context) error {
	var doc T
	idxModels := doc.IndexModels()
	if len(idxModels) == 0 {
		return nil
	}
	_, err := r.collection.Indexes().CreateMany(ctx, idxModels)
	return translateError(err)
}

// withNotDeleted appends a soft-delete guard. In MongoDB {deleted_at: null}
// matches both an explicit null and a missing field, so non-deleted documents
// (which omit the field) are included.
func withNotDeleted(filter bson.D) bson.D {
	return append(append(bson.D{}, filter...), bson.E{Key: "deleted_at", Value: nil})
}
