package server

import (
	"context"
	"errors"
	"fmt"
	"net"
	"sync"
)

// Server accepts inbound TCP connections and dispatches them to Handler.
type Server struct {
	listenAddress string
	handler       *Handler

	wg sync.WaitGroup

	connectionSlots chan struct{}

	ready chan struct{}

	addrMu       sync.RWMutex
	boundAddress string
}

func New(
	listenAddress string,
	handler *Handler,
	maxConnections int,
) *Server {
	if maxConnections <= 0 {
		maxConnections = 1
	}

	return &Server{
		listenAddress:   listenAddress,
		handler:         handler,
		connectionSlots: make(chan struct{}, maxConnections),
		ready:           make(chan struct{}),
	}
}

// Ready is closed once the TCP listener has successfully started.
func (s *Server) Ready() <-chan struct{} {
	return s.ready
}

// Addr returns the actual bound listener address.
//
// This is especially useful when ListenAddress uses port 0 and the OS
// dynamically allocates an available port.
func (s *Server) Addr() string {
	s.addrMu.RLock()
	defer s.addrMu.RUnlock()

	return s.boundAddress
}

// Run starts the BirdProxy TCP listener.
//
// Cancellation closes the listener, prevents new connections and waits for
// active handlers to finish.
func (s *Server) Run(ctx context.Context) error {
	listener, err := net.Listen("tcp", s.listenAddress)
	if err != nil {
		return fmt.Errorf(
			"listen on %s: %w",
			s.listenAddress,
			err,
		)
	}

	defer listener.Close()

	s.addrMu.Lock()
	s.boundAddress = listener.Addr().String()
	s.addrMu.Unlock()

	close(s.ready)

	shutdownWatcherDone := make(chan struct{})

	go func() {
		select {
		case <-ctx.Done():
			_ = listener.Close()

		case <-shutdownWatcherDone:
		}
	}()

	defer close(shutdownWatcherDone)

	for {
		client, err := listener.Accept()
		if err != nil {
			if ctx.Err() != nil {
				break
			}

			if errors.Is(err, net.ErrClosed) {
				break
			}

			return fmt.Errorf("accept connection: %w", err)
		}

		select {
		case s.connectionSlots <- struct{}{}:
			// Connection slot acquired.

		case <-ctx.Done():
			_ = client.Close()

			s.wg.Wait()

			return nil
		}

		s.wg.Add(1)

		go func(conn net.Conn) {
			defer s.wg.Done()

			defer func() {
				<-s.connectionSlots
			}()

			if err := s.handler.Handle(ctx, conn); err != nil {
				fmt.Printf(
					"connection error client=%s error=%v\n",
					conn.RemoteAddr(),
					err,
				)
			}
		}(client)
	}

	s.wg.Wait()

	return nil
}
