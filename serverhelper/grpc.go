package serverhelper

import (
	"context"

	"buf.build/go/protovalidate"
	"github.com/dangngochoainam/gopkg/commonhelper"
	"github.com/dangngochoainam/gopkg/grpcloggingmiddlewarehelper"
	"github.com/dangngochoainam/gopkg/grpcmiddlewarehelper"
	"github.com/dangngochoainam/gopkg/loghelper"
	"github.com/grpc-ecosystem/go-grpc-middleware/v2/interceptors/logging"
	"google.golang.org/grpc"
)

func CreateGrpcServer() *grpc.Server {
	validator, err := protovalidate.New()
	if err != nil {
		panic(err)
	}

	fieldsFromCtxFn := func(ctx context.Context) logging.Fields {
		return logging.Fields{
			"traceId", ctx.Value(commonhelper.TRACE_ID),
		}
	}
	loggingOptions := []logging.Option{logging.WithLogOnEvents(logging.PayloadReceived, logging.PayloadSent),
		logging.WithFieldsFromContext(fieldsFromCtxFn),
	}

	// Prometheus metrics

	// All interceptors should be self handler panic, it not throw panic
	grpcMiddlewareServerOption := grpc.ChainUnaryInterceptor(
		grpcmiddlewarehelper.SetIDUnaryServerInterceptor(),
		grpcmiddlewarehelper.CustomProtovalidateUnaryServerInterceptor(validator),
		grpcloggingmiddlewarehelper.LoggingUnaryServerInterceptor(loghelper.Logger.Desugar(), loggingOptions...),
		grpcmiddlewarehelper.RecoveryUnaryServerInterceptor(),
	)

	grpcServer := grpc.NewServer(grpcMiddlewareServerOption)

	return grpcServer
}
