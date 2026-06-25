package mongodbhelper

import (
	"errors"

	"github.com/dangngochoainam/gopkg/responsehelper"
	"go.mongodb.org/mongo-driver/v2/mongo"
)

// translateError maps MongoDB driver errors to domain errors from responsehelper
// so the API layer renders consistent status/reason codes. Unrecognized errors
// pass through unchanged.
func translateError(err error) error {
	if err == nil {
		return nil
	}
	if errors.Is(err, mongo.ErrNoDocuments) {
		return responsehelper.ErrNotFound
	}
	if mongo.IsDuplicateKeyError(err) {
		return responsehelper.ErrConflict
	}
	return err
}
