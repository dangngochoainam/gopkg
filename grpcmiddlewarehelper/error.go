package grpcmiddlewarehelper

import (
	"context"
	"errors"

	"github.com/dangngochoainam/gopkg/responsehelper"
	"google.golang.org/genproto/googleapis/rpc/errdetails"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/protoadapt"
)

// Reasons this package attaches on its own; every other reason comes from the
// *responsehelper.Error the handler returned.
const (
	ReasonValidationFailed = "VALIDATION_FAILED"
	ReasonDeadlineExceeded = "DEADLINE_EXCEEDED"
	ReasonCanceled         = "CANCELED"
	ReasonInternal         = "INTERNAL_SERVER_ERROR"
)

// ToStatus converts a domain error into a gRPC status carrying an ErrorInfo.
// An error that already is a gRPC status is returned unchanged. Context errors
// are checked first, then a *responsehelper.Error anywhere in the chain; any
// other error becomes Internal.
func ToStatus(err error, domain string) *status.Status {
	if st, ok := status.FromError(err); ok {
		return st
	}

	code, reason := codes.Internal, ReasonInternal
	var domainErr *responsehelper.Error
	switch {
	case errors.Is(err, context.DeadlineExceeded):
		code, reason = codes.DeadlineExceeded, ReasonDeadlineExceeded
	case errors.Is(err, context.Canceled):
		code, reason = codes.Canceled, ReasonCanceled
	case errors.As(err, &domainErr):
		code, reason = domainErr.Code, domainErr.Reason
	}

	return withDetails(status.New(code, err.Error()), &errdetails.ErrorInfo{Reason: reason, Domain: domain})
}

// ErrorUnaryServerInterceptor converts every error a handler returns into a
// gRPC status via ToStatus.
func ErrorUnaryServerInterceptor(domain string) grpc.UnaryServerInterceptor {
	return func(ctx context.Context, req any, info *grpc.UnaryServerInfo, handler grpc.UnaryHandler) (any, error) {
		resp, err := handler(ctx, req)
		if err != nil {
			return nil, ToStatus(err, domain).Err()
		}
		return resp, nil
	}
}

// withDetails attaches details to st, falling back to st without details if
// they cannot be marshalled.
func withDetails(st *status.Status, details ...protoadapt.MessageV1) *status.Status {
	withDetails, err := st.WithDetails(details...)
	if err != nil {
		return st
	}
	return withDetails
}
