package mongodbhelper

import (
	"errors"

	"github.com/dangngochoainam/gopkg/responsehelper"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"google.golang.org/grpc/codes"
)

// Errors translateError returns; grpcmiddlewarehelper.ToStatus maps them to
// NotFound and AlreadyExists.
var (
	ErrNotFound = responsehelper.New(codes.NotFound, "NOT_FOUND", "not found")
	ErrConflict = responsehelper.New(codes.AlreadyExists, "CONFLICT", "conflict")
)

// translateError maps MongoDB driver errors to this package's domain errors so
// the API layer renders consistent status/reason codes. Unrecognized errors
// pass through unchanged.
func translateError(err error) error {
	if err == nil {
		return nil
	}
	if errors.Is(err, mongo.ErrNoDocuments) {
		return ErrNotFound
	}
	if mongo.IsDuplicateKeyError(err) {
		return ErrConflict
	}
	return err
}
