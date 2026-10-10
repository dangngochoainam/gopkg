package grpcclienthelper

import (
	"net"
	"strconv"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

type GrpcClientConfig struct {
	Host string
	Port uint32
}

// Target renders the config as a gRPC target string. JoinHostPort brackets
// IPv6 literals, which gRPC requires.
func (c *GrpcClientConfig) Target() string {
	return net.JoinHostPort(c.Host, strconv.FormatUint(uint64(c.Port), 10))
}

// NewClientConn creates a gRPC client connection to the configured host:port.
//
// The connection is lazy: nothing is dialled until the first RPC, so a non-nil
// error here means bad configuration, not an unreachable server.
//
// Transport security defaults to insecure (plaintext), intended for traffic
// that never leaves the internal network. Pass grpc.WithTransportCredentials
// to override it.
//
// The caller owns the returned connection and must Close it on shutdown.
func NewClientConn(config *GrpcClientConfig, opts ...grpc.DialOption) (*grpc.ClientConn, error) {
	dialOpts := append(
		[]grpc.DialOption{grpc.WithTransportCredentials(insecure.NewCredentials())},
		opts...,
	)

	return grpc.NewClient(config.Target(), dialOpts...)
}
