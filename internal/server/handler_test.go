package server

import (
	"context"
	"net"
	"strings"
	"testing"
	"time"
)

func TestHandlerUpstreamUnavailable(t *testing.T) {
	// Reserve a local port and immediately close it.
	// Dialing that address should fail.
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("listen: %v", err)
	}

	upstreamAddress := listener.Addr().String()

	if err := listener.Close(); err != nil {
		t.Fatalf("close listener: %v", err)
	}

	client, proxySide := net.Pipe()
	defer client.Close()

	handler := NewHandler(
		upstreamAddress,
		500*time.Millisecond,
	)

	err = handler.Handle(
		context.Background(),
		proxySide,
	)

	if err == nil {
		t.Fatal("expected upstream dial failure")
	}

	if !strings.Contains(err.Error(), "dial upstream") {
		t.Fatalf(
			"unexpected error: %v",
			err,
		)
	}
}

func TestHandlerCancellationClosesEstablishedRelay(t *testing.T) {
	upstreamListener, err := net.Listen(
		"tcp",
		"127.0.0.1:0",
	)
	if err != nil {
		t.Fatalf("upstream listen: %v", err)
	}

	defer upstreamListener.Close()

	upstreamAccepted := make(chan net.Conn, 1)
	upstreamAcceptErr := make(chan error, 1)

	go func() {
		conn, err := upstreamListener.Accept()

		if err != nil {
			upstreamAcceptErr <- err
			return
		}

		upstreamAccepted <- conn
	}()

	client, proxySide := net.Pipe()
	defer client.Close()

	ctx, cancel := context.WithCancel(
		context.Background(),
	)
	defer cancel()

	handler := NewHandler(
		upstreamListener.Addr().String(),
		2*time.Second,
	)

	handlerResult := make(chan error, 1)

	go func() {
		handlerResult <- handler.Handle(
			ctx,
			proxySide,
		)
	}()

	var upstream net.Conn

	select {
	case upstream = <-upstreamAccepted:
		defer upstream.Close()

	case err := <-upstreamAcceptErr:
		t.Fatalf("upstream accept: %v", err)

	case <-time.After(2 * time.Second):
		t.Fatal("timeout waiting for upstream connection")
	}

	// At this point:
	//
	// client <-> BirdProxy <-> upstream
	//
	// is established and idle.
	//
	// Cancelling the server context must terminate the relay even though
	// neither peer has sent FIN.
	cancel()

	select {
	case err := <-handlerResult:
		if err != nil {
			t.Fatalf(
				"handler returned error during cancellation: %v",
				err,
			)
		}

	case <-time.After(2 * time.Second):
		t.Fatal(
			"handler did not terminate after context cancellation",
		)
	}
}
