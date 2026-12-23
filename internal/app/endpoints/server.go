package endpoints

import (
	"context"
	"errors"
	"log"
	"net"
	"net/http"
	"time"

	"google.golang.org/grpc"
)

// Serve stops all workers when one exits or the parent context is canceled.
func Serve(ctx context.Context, server *grpc.Server, httpServer *http.Server, listener, web net.Listener, consume func(context.Context) error) error {
	ctx, cancelWorkers := context.WithCancel(ctx)
	defer cancelWorkers()
	remaining := 2
	done := make(chan error, 3)
	if consume != nil {
		remaining++
		go func() {
			err := consume(ctx)
			if errors.Is(err, context.Canceled) && ctx.Err() != nil {
				err = nil
			}
			done <- err
		}()
	}

	go func() {
		err := server.Serve(listener)
		// Остановка может начаться до первого вызова Serve.
		if errors.Is(err, grpc.ErrServerStopped) && ctx.Err() != nil {
			err = nil
		}
		done <- err
	}()

	go func() {
		err := httpServer.Serve(web)

		if errors.Is(err, http.ErrServerClosed) {
			err = nil
		}

		done <- err
	}()

	log.Printf(
		"gRPC %s, HTTP %s",
		listener.Addr(),
		web.Addr(),
	)

	var result error

	select {
	case result = <-done:
		remaining--

	case <-ctx.Done():
	}

	cancelWorkers()
	shutdown, cancel := context.WithTimeout(
		context.Background(),
		5*time.Second,
	)
	defer cancel()

	timer := time.AfterFunc(
		5*time.Second,
		server.Stop,
	)

	if err := httpServer.Shutdown(shutdown); err != nil {
		httpServer.Close()

		result = errors.Join(
			result,
			err,
		)
	}

	server.GracefulStop()

	timer.Stop()

	for range remaining {
		result = errors.Join(
			result,
			<-done,
		)
	}

	return result
}
