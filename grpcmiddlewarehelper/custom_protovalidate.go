package grpcmiddlewarehelper

import (
	"context"
	"errors"
	"strings"

	"buf.build/go/protovalidate"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/proto"
)

func CustomProtovalidateUnaryServerInterceptor(validator protovalidate.Validator) grpc.UnaryServerInterceptor {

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
				st := status.New(codes.InvalidArgument, parseValidationError(valErr))
				return nil, st.Err()
			}
			return nil, status.Error(codes.Internal, customErr.Error())
		}

		return handler(ctx, req)
	}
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
