package grpcmiddlewarehelper

import (
	"context"

	"github.com/dangngochoainam/gopkg/commonhelper"
	"github.com/google/uuid"
	"google.golang.org/grpc"
	"google.golang.org/grpc/metadata"
)

func SetIDUnaryServerInterceptor() grpc.UnaryServerInterceptor {
	return func(ctx context.Context, req any, info *grpc.UnaryServerInfo, handler grpc.UnaryHandler) (any, error) {

		metadata, ok := metadata.FromIncomingContext(ctx)
		if ok {
			listValue := metadata.Get(string(commonhelper.TRACE_ID))

			traceId := uuid.New().String()
			if len(listValue) > 0 {
				traceId = listValue[0]
			}
			ctx = context.WithValue(ctx, commonhelper.TRACE_ID, traceId)
		}
		return handler(ctx, req)
	}
}
