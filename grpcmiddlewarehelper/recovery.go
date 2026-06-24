package grpcmiddlewarehelper

import (
	"errors"
	"fmt"
	"runtime/debug"

	"github.com/grpc-ecosystem/go-grpc-middleware/v2/interceptors/recovery"
	"google.golang.org/grpc"
)

func RecoveryUnaryServerInterceptor() grpc.UnaryServerInterceptor {

	recoveryHandlerFunc := func(p any) (err error) {
		fmt.Printf("panic caught: %v\n", p)
		fmt.Printf("stack trace: %s", debug.Stack())
		return errors.New("Something went wrong!!!")
	}

	options := []recovery.Option{
		recovery.WithRecoveryHandler(recoveryHandlerFunc),
	}

	return recovery.UnaryServerInterceptor(options...)
}
