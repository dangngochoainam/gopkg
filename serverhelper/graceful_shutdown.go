package serverhelper

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"google.golang.org/grpc"
)

func HandleGracefulShutdownServer(grpcServer *grpc.Server, httpServer *http.Server) {
	if grpcServer == nil || httpServer == nil {
		log.Fatal("gRPC server or http server is not initialized")
	}
	signals := make(chan os.Signal, 1)
	signal.Notify(signals, syscall.SIGTERM, syscall.SIGINT, syscall.SIGHUP)
	for {
		signal := <-signals
		if signal == syscall.SIGINT || signal == syscall.SIGTERM {
			// Shutdown http server gracefully
			ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
			defer cancel()
			err := httpServer.Shutdown(ctx)
			if err != nil {
				log.Fatal("Error while shutting down http server: ", err)
			}

			// Shutdown gRPC server gracefully
			timer := time.AfterFunc(5*time.Second, func() {
				log.Println("Graceful shutdown timeout")
				grpcServer.Stop()
			})
			defer timer.Stop()

			grpcServer.GracefulStop()
			log.Println("Graceful shutdown complete")
			return
		}
		if signal == syscall.SIGHUP {
			log.Println("Received SIGHUP signal")
			return
		}
	}
}
