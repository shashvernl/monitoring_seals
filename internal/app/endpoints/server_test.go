package endpoints

import (
	"context"
	"errors"
	"net"
	"net/http"
	"testing"
	"time"

	"google.golang.org/grpc"
)

func listenLocal(t *testing.T) net.Listener {
	t.Helper()
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { l.Close() })
	return l
}

func TestHTTPShutdown(t *testing.T) {
	rpc, web := listenLocal(t), listenLocal(t)
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	defer cancel()
	done := make(chan error, 1)
	server := &http.Server{Handler: http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(http.StatusNoContent) })}
	go func() { done <- Serve(ctx, grpc.NewServer(), server, rpc, web, nil) }()
	req, err := http.NewRequestWithContext(ctx, "GET", "http://"+web.Addr().String()+"/", nil)
	if err != nil {
		t.Fatal(err)
	}
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	res.Body.Close()
	if res.StatusCode != 204 {
		t.Fatalf("HTTP %d", res.StatusCode)
	}
	cancel()
	select {
	case err := <-done:
		if err != nil {
			t.Fatal(err)
		}
	case <-time.After(7 * time.Second):
		t.Fatal("серверы не остановились")
	}
	for _, l := range []net.Listener{web, rpc} {
		if err := l.Close(); !errors.Is(err, net.ErrClosed) {
			t.Errorf("порт не закрыт: %v", err)
		}
	}
}

func TestHTTPFailureStopsGRPC(t *testing.T) {
	rpc, web := listenLocal(t), listenLocal(t)
	web.Close()
	ctx, cancel := context.WithTimeout(t.Context(), 3*time.Second)
	defer cancel()
	if err := Serve(ctx, grpc.NewServer(), &http.Server{}, rpc, web, nil); !errors.Is(err, net.ErrClosed) {
		t.Fatalf("ошибка HTTP потеряна: %v", err)
	}
}
func TestStatisticsShutdown(t *testing.T) {
	for _, fail := range []bool{false, true} {
		l := listenLocal(t)
		ctx, cancel := context.WithTimeout(t.Context(), 4*time.Second)
		failure := errors.New("consumer failed")
		err := Serve(ctx, grpc.NewServer(), &http.Server{}, l, listenLocal(t), func(c context.Context) error {
			if fail {
				return failure
			}
			cancel()
			<-c.Done()
			return c.Err()
		})
		cancel()
		if fail && !errors.Is(err, failure) || !fail && err != nil {
			t.Fatalf("ошибка завершения: %v", err)
		}
		if err := l.Close(); !errors.Is(err, net.ErrClosed) {
			t.Errorf("порт не закрыт: %v", err)
		}
	}
}
