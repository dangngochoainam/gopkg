package authhelper

import (
	"context"

	"google.golang.org/grpc"
)

type AuthMiddleware interface {
	AuthFunc(ctx context.Context) (context.Context, error)
	IsPublicRoute(path string) bool
}

func AuthUnaryServerInterceptor(authMiddleware AuthMiddleware) grpc.UnaryServerInterceptor {
	return func(ctx context.Context, req any, info *grpc.UnaryServerInfo, handler grpc.UnaryHandler) (resp any, err error) {
		if authMiddleware.IsPublicRoute(info.FullMethod) {
			return handler(ctx, req)
		}
		newCtx, err := authMiddleware.AuthFunc(ctx)
		if err != nil {
			return nil, err
		}
		return handler(newCtx, req)
	}
}
