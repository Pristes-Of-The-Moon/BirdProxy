package server

import (
	"context"
	"errors"
	"io"
	"net"
	"testing"
	"time"
)

func TestServerEndToEndTCPRelay(t *testing.T) {
	// ----------------------------------------------------------
	// Start real upstream TCP echo server.
	// ----------------------------------------------------------

	upstreamListener, err := net.Listen(
		"tcp",
		"127.0.0.1:0",
	)
	if err != nil {
		t.Fatalf("upstream listen: %v", err)
	}

	defer upstreamListener.Close()

	upstreamDone := make(chan error, 1)

	go func() {
		conn, err := upstreamListener.Accept()
		if err != nil {
			upstreamDone <- err
			return
		}

		defer conn.Close()

		buffer := make([]byte, 4096)

		for {
			n, err := conn.Read(buffer)

			if n > 0 {
				if _, writeErr := conn.Write(buffer[:n]); writeErr != nil {
					upstreamDone <- writeErr
					return
				}
			}

			if err != nil {
				if errors.Is(err, io.EOF) {
					upstreamDone <- nil
					return
				}

				upstreamDone <- err
				return
			}
		}
	}()

	// ----------------------------------------------------------
	// Start BirdProxy on a dynamically allocated local port.
	// ----------------------------------------------------------

	handler := NewHandler(
		upstreamListener.Addr().String(),
		2*time.Second,
	)

	proxy := New(
		"127.0.0.1:0",
		handler,
		16,
	)

	ctx, cancel := context.WithCancel(
		context.Background(),
	)
	defer cancel()

	serverDone := make(chan error, 1)

	go func() {
		serverDone <- proxy.Run(ctx)
	}()

	select {
	case <-proxy.Ready():

	case err := <-serverDone:
		t.Fatalf(
			"BirdProxy stopped before becoming ready: %v",
			err,
		)

	case <-time.After(2 * time.Second):
		t.Fatal("timeout waiting for BirdProxy readiness")
	}

	if proxy.Addr() == "" {
		t.Fatal("BirdProxy returned empty bound address")
	}

	// ----------------------------------------------------------
	// Connect real TCP client to BirdProxy.
	// ----------------------------------------------------------

	client, err := net.DialTimeout(
		"tcp",
		proxy.Addr(),
		2*time.Second,
	)
	if err != nil {
		t.Fatalf(
			"dial BirdProxy %s: %v",
			proxy.Addr(),
			err,
		)
	}

	_ = client.SetDeadline(
		time.Now().Add(2 * time.Second),
	)

	payload := []byte(
		"birdproxy-end-to-end-test",
	)

	if _, err := client.Write(payload); err != nil {
		client.Close()
		t.Fatalf("client write: %v", err)
	}

	response := make([]byte, len(payload))

	if _, err := io.ReadFull(client, response); err != nil {
		client.Close()
		t.Fatalf("client read: %v", err)
	}

	if string(response) != string(payload) {
		client.Close()

		t.Fatalf(
			"unexpected response: got %q want %q",
			string(response),
			string(payload),
		)
	}

	// ----------------------------------------------------------
	// Close client and stop BirdProxy.
	// ----------------------------------------------------------

	if err := client.Close(); err != nil {
		t.Fatalf("client close: %v", err)
	}

	cancel()

	select {
	case err := <-serverDone:
		if err != nil {
			t.Fatalf(
				"BirdProxy shutdown returned error: %v",
				err,
			)
		}

	case <-time.After(2 * time.Second):
		t.Fatal("BirdProxy did not shut down")
	}

	select {
	case err := <-upstreamDone:
		if err != nil {
			t.Fatalf(
				"upstream returned error: %v",
				err,
			)
		}

	case <-time.After(2 * time.Second):
		t.Fatal("upstream connection did not terminate")
	}
}
