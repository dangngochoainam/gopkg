package serverhelper

import (
	"context"

	"buf.build/go/protovalidate"
	"github.com/dangngochoainam/gopkg/authhelper"
	"github.com/dangngochoainam/gopkg/commonhelper"
	"github.com/dangngochoainam/gopkg/grpcloggingmiddlewarehelper"
	"github.com/dangngochoainam/gopkg/grpcmiddlewarehelper"
	"github.com/dangngochoainam/gopkg/loghelper"
	"github.com/dangngochoainam/gopkg/prometheushelper"
	"github.com/grpc-ecosystem/go-grpc-middleware/v2/interceptors/logging"
	grpc_prometheus "github.com/grpc-ecosystem/go-grpc-prometheus"
	"github.com/prometheus/client_golang/prometheus"
	"google.golang.org/grpc"
)

type grpcServerConfig struct {
	authMiddleware     authhelper.AuthMiddleware
	prometheusRegistry *prometheus.Registry
	serviceName        string
}

type GrpcServerOption func(*grpcServerConfig)

func WithAuthMiddleware(authMiddleware authhelper.AuthMiddleware) GrpcServerOption {
	return func(c *grpcServerConfig) {
		c.authMiddleware = authMiddleware
	}
}

func WithPrometheusRegistry(registry *prometheus.Registry) GrpcServerOption {
	return func(c *grpcServerConfig) {
		c.prometheusRegistry = registry
	}
}

// WithServiceName sets the ErrorInfo domain attached to every error the server returns.
func WithServiceName(name string) GrpcServerOption {
	return func(c *grpcServerConfig) {
		c.serviceName = name
	}
}

func CreateGrpcServer(opts ...GrpcServerOption) *grpc.Server {
	cfg := &grpcServerConfig{}
	for _, opt := range opts {
		opt(cfg)
	}

	validator, err := protovalidate.New()
	if err != nil {
		panic(err)
	}

	fieldsFromCtxFn := func(ctx context.Context) logging.Fields {
		return logging.Fields{
			"traceId", ctx.Value(commonhelper.TRACE_ID),
		}
	}
	loggingOptions := []logging.Option{
		logging.WithLogOnEvents(logging.PayloadReceived, logging.PayloadSent),
		logging.WithFieldsFromContext(fieldsFromCtxFn),
	}

	interceptors := []grpc.UnaryServerInterceptor{}

	var grpcMetrics *grpc_prometheus.ServerMetrics
	if cfg.prometheusRegistry != nil {
		grpcMetrics = grpc_prometheus.NewServerMetrics()
		grpcMetrics.EnableHandlingTimeHistogram(grpc_prometheus.WithHistogramBuckets([]float64{0.1, 0.5, 1, 2.5, 5, 10}))
		cfg.prometheusRegistry.MustRegister(grpcMetrics)
		interceptors = append(interceptors,
			prometheushelper.GetActiveConnectionsGaugeUnaryServerInterceptor(cfg.prometheusRegistry),
			grpcMetrics.UnaryServerInterceptor(),
		)
	}

	interceptors = append(interceptors,
		grpcmiddlewarehelper.SetIDUnaryServerInterceptor(),
		grpcmiddlewarehelper.CustomProtovalidateUnaryServerInterceptor(validator, cfg.serviceName),
		grpcloggingmiddlewarehelper.LoggingUnaryServerInterceptor(loghelper.Logger.Desugar(), loggingOptions...),
		// Logging and metrics outside see the final status; raw errors from auth
		// and the errors.New from recovery inside are converted here.
		grpcmiddlewarehelper.ErrorUnaryServerInterceptor(cfg.serviceName),
	)

	if cfg.authMiddleware != nil {
		interceptors = append(interceptors, authhelper.AuthUnaryServerInterceptor(cfg.authMiddleware))
	}

	interceptors = append(interceptors, grpcmiddlewarehelper.RecoveryUnaryServerInterceptor())

	grpcServer := grpc.NewServer(grpc.ChainUnaryInterceptor(interceptors...))

	if grpcMetrics != nil {
		grpcMetrics.InitializeMetrics(grpcServer)
	}

	return grpcServer
}
