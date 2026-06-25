package mongodbhelper

import (
	"context"

	"go.mongodb.org/mongo-driver/v2/mongo/options"
	"go.mongodb.org/mongo-driver/v2/mongo/readconcern"
	"go.mongodb.org/mongo-driver/v2/mongo/writeconcern"
)

// TransactionManager runs work inside a single MongoDB session transaction so
// writes across multiple collections commit or roll back atomically.
type TransactionManager interface {
	// Do executes fn inside a transaction. Repository operations invoked with the
	// ctx passed to fn join the transaction automatically — the session rides in
	// the context, so there is no WithTx rebinding.
	//
	// IMPORTANT: fn may run more than once. WithTransaction retries on transient
	// transaction errors and unknown commit results, so fn MUST be idempotent and
	// contain only database operations (no external side effects such as HTTP
	// calls or message publishes).
	Do(ctx context.Context, fn func(ctx context.Context) error) error
}

type transactionManager struct {
	helper MongoDBHelper
}

// NewTransactionManager builds a TransactionManager from the MongoDB helper.
func NewTransactionManager(helper MongoDBHelper) TransactionManager {
	return &transactionManager{helper: helper}
}

func (m *transactionManager) Do(ctx context.Context, fn func(ctx context.Context) error) error {
	session, err := m.helper.GetClient().StartSession()
	if err != nil {
		return err
	}
	defer session.EndSession(ctx)

	txnOpts := options.Transaction().
		SetWriteConcern(writeconcern.Majority()).
		SetReadConcern(readconcern.Majority())

	_, err = session.WithTransaction(ctx, func(ctx context.Context) (any, error) {
		return nil, fn(ctx)
	}, txnOpts)
	return err
}
