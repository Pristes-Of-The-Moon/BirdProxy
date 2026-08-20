package server

import (
	"context"
	"fmt"
	"net"
	"time"

	tcprelay "github.com/Pristes-Of-The-Moon/BirdProxy/internal/transport/tcp"
)

// Handler owns the lifecycle of a proxied client connection.
type Handler struct {
	upstreamAddress string
	connectTimeout  time.Duration
}

func NewHandler(
	upstreamAddress string,
	connectTimeout time.Duration,
) *Handler {
	return &Handler{
		upstreamAddress: upstreamAddress,
		connectTimeout:  connectTimeout,
	}
}

// Handle creates the upstream connection and starts bidirectional relay.
//
// Socket ownership:
//
//	Handler
//	   |
//	   +-- client connection
//	   |
//	   +-- upstream connection
//
// If ctx is cancelled, both sockets are closed so that any blocked relay
// goroutines are released.
func (h *Handler) Handle(
	ctx context.Context,
	client net.Conn,
) error {
	defer client.Close()

	dialer := net.Dialer{
		Timeout: h.connectTimeout,
	}

	upstream, err := dialer.DialContext(
		ctx,
		"tcp",
		h.upstreamAddress,
	)
	if err != nil {
		return fmt.Errorf(
			"dial upstream %s: %w",
			h.upstreamAddress,
			err,
		)
	}

	defer upstream.Close()

	relayDone := make(chan struct{})

	go func() {
		select {
		case <-ctx.Done():
			_ = client.Close()
			_ = upstream.Close()

		case <-relayDone:
		}
	}()

	err = tcprelay.Relay(client, upstream)

	close(relayDone)

	// Context cancellation is an expected shutdown path.
	if ctx.Err() != nil {
		return nil
	}

	if err != nil {
		return fmt.Errorf("relay connection: %w", err)
	}

	return nil
}
