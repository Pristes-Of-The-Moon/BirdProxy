package tcp

import (
	"errors"
	"io"
	"net"
	"sync"
)

// Relay copies bytes bidirectionally between client and upstream.
//
// Direction 1:
// client -> upstream
//
// Direction 2:
// upstream -> client
//
// When one direction reaches EOF, Relay attempts a TCP half-close so the
// opposite direction can continue draining remaining data.
func Relay(client net.Conn, upstream net.Conn) error {
	var wg sync.WaitGroup

	errCh := make(chan error, 2)

	wg.Add(2)

	go func() {
		defer wg.Done()

		_, err := io.Copy(upstream, client)

		if tcpConn, ok := upstream.(*net.TCPConn); ok {
			_ = tcpConn.CloseWrite()
		}

		errCh <- normalizeCopyError(err)
	}()

	go func() {
		defer wg.Done()

		_, err := io.Copy(client, upstream)

		if tcpConn, ok := client.(*net.TCPConn); ok {
			_ = tcpConn.CloseWrite()
		}

		errCh <- normalizeCopyError(err)
	}()

	wg.Wait()
	close(errCh)

	var result error

	for err := range errCh {
		if err != nil {
			result = errors.Join(result, err)
		}
	}

	return result
}

func normalizeCopyError(err error) error {
	if err == nil {
		return nil
	}

	if errors.Is(err, net.ErrClosed) {
		return nil
	}

	return err
}
