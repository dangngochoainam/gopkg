package grpcloggingmiddlewarehelper

import (
	"github.com/grpc-ecosystem/go-grpc-middleware/v2/interceptors/logging"
	"go.uber.org/zap"
	"google.golang.org/grpc"
)

func LoggingUnaryServerInterceptor(logger *zap.Logger, options ...logging.Option) grpc.UnaryServerInterceptor {
	// fieldsFromCtxFn := func(ctx context.Context) logging.Fields {
	// 	return logging.Fields{
	// 		"traceId", ctx.Value(commonhelper.TRACE_ID),
	// 	}
	// }

	// options := []logging.Option{logging.WithLogOnEvents(logging.PayloadReceived, logging.PayloadSent),
	// 	logging.WithFieldsFromContext(fieldsFromCtxFn),
	// }

	return logging.UnaryServerInterceptor(InterceptorZapLogger(logger), options...)
}
