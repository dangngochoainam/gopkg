package grpcmiddlewarehelper

import (
	"context"
	"errors"
	"strings"

	"buf.build/go/protovalidate"
	"google.golang.org/genproto/googleapis/rpc/errdetails"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/proto"
)

func CustomProtovalidateUnaryServerInterceptor(validator protovalidate.Validator, domain string) grpc.UnaryServerInterceptor {

	return func(
		ctx context.Context,
		req interface{},
		info *grpc.UnaryServerInfo,
		handler grpc.UnaryHandler,
	) (resp interface{}, err error) {
		msg, ok := req.(proto.Message)
		if !ok {
			return nil, status.Errorf(codes.Internal, "unsupported message type: %T", req)
		}

		customErr := validator.Validate(msg)
		if customErr != nil {
			var valErr *protovalidate.ValidationError
			if errors.As(customErr, &valErr) {
				return nil, validationStatus(valErr, domain).Err()
			}
			return nil, status.Error(codes.Internal, customErr.Error())
		}

		return handler(ctx, req)
	}
}

// validationStatus builds the InvalidArgument status for a protovalidate failure.
func validationStatus(valErr *protovalidate.ValidationError, domain string) *status.Status {
	violations := make([]*errdetails.BadRequest_FieldViolation, 0, len(valErr.Violations))
	for _, v := range valErr.Violations {
		violations = append(violations, &errdetails.BadRequest_FieldViolation{
			Field:       protovalidate.FieldPathString(v.Proto.GetField()),
			Description: v.Proto.GetMessage(),
		})
	}

	return withDetails(status.New(codes.InvalidArgument, parseValidationError(valErr)),
		&errdetails.ErrorInfo{Reason: ReasonValidationFailed, Domain: domain},
		&errdetails.BadRequest{FieldViolations: violations},
	)
}

func parseValidationError(valErr *protovalidate.ValidationError) string {
	if valErr == nil {
		return ""
	}
	switch len(valErr.Violations) {
	case 0:
		return ""
	case 1:
		return "validation error: " + valErr.Violations[0].String()
	default:
		bldr := &strings.Builder{}
		bldr.WriteString("validation errors:")
		for _, violation := range valErr.Violations {
			bldr.WriteString("\n - ")
			bldr.WriteString(violation.String())
		}
		return bldr.String()
	}
}
