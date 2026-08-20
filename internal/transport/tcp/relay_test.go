package tcp

import (
	"io"
	"net"
	"testing"
	"time"
)

// tcpPair creates two ends of a real local TCP connection.
//
// returned values:
//
//	external <-------- TCP --------> proxy
func tcpPair(t *testing.T) (*net.TCPConn, *net.TCPConn) {
	t.Helper()

	listener, err := net.ListenTCP(
		"tcp",
		&net.TCPAddr{
			IP:   net.ParseIP("127.0.0.1"),
			Port: 0,
		},
	)
	if err != nil {
		t.Fatalf("listen: %v", err)
	}

	defer listener.Close()

	acceptCh := make(chan *net.TCPConn, 1)
	errCh := make(chan error, 1)

	go func() {
		conn, err := listener.AcceptTCP()
		if err != nil {
			errCh <- err
			return
		}

		acceptCh <- conn
	}()

	external, err := net.DialTCP(
		"tcp",
		nil,
		listener.Addr().(*net.TCPAddr),
	)
	if err != nil {
		t.Fatalf("dial: %v", err)
	}

	select {
	case proxy := <-acceptCh:
		return external, proxy

	case err := <-errCh:
		external.Close()
		t.Fatalf("accept: %v", err)

	case <-time.After(2 * time.Second):
		external.Close()
		t.Fatal("timeout waiting for TCP accept")
	}

	return nil, nil
}

func TestRelayBidirectionalAndHalfClose(t *testing.T) {
	client, proxyClient := tcpPair(t)
	proxyUpstream, upstream := tcpPair(t)

	defer client.Close()
	defer proxyClient.Close()
	defer proxyUpstream.Close()
	defer upstream.Close()

	relayResult := make(chan error, 1)

	go func() {
		relayResult <- Relay(proxyClient, proxyUpstream)
	}()

	// ----------------------------------------------------------
	// CLIENT -> UPSTREAM
	// ----------------------------------------------------------

	request := []byte("hello-from-client")

	if _, err := client.Write(request); err != nil {
		t.Fatalf("client write: %v", err)
	}

	// Client has finished sending, but it still wants to receive.
	if err := client.CloseWrite(); err != nil {
		t.Fatalf("client CloseWrite: %v", err)
	}

	receivedRequest := make([]byte, len(request))

	if _, err := io.ReadFull(upstream, receivedRequest); err != nil {
		t.Fatalf("upstream read: %v", err)
	}

	if string(receivedRequest) != string(request) {
		t.Fatalf(
			"unexpected upstream payload: got %q want %q",
			string(receivedRequest),
			string(request),
		)
	}

	// BirdProxy should propagate the client's FIN toward the upstream.
	//
	// Therefore, after reading the request, upstream should eventually
	// receive EOF on its read side.
	_ = upstream.SetReadDeadline(
		time.Now().Add(2 * time.Second),
	)

	buffer := make([]byte, 1)

	n, err := upstream.Read(buffer)

	if n != 0 || err != io.EOF {
		t.Fatalf(
			"expected upstream EOF after client half-close: n=%d err=%v",
			n,
			err,
		)
	}

	// Remove deadline for remaining operations.
	_ = upstream.SetReadDeadline(time.Time{})

	// ----------------------------------------------------------
	// UPSTREAM -> CLIENT
	// ----------------------------------------------------------

	response := []byte("hello-from-upstream")

	if _, err := upstream.Write(response); err != nil {
		t.Fatalf("upstream write: %v", err)
	}

	if err := upstream.CloseWrite(); err != nil {
		t.Fatalf("upstream CloseWrite: %v", err)
	}

	receivedResponse := make([]byte, len(response))

	if _, err := io.ReadFull(client, receivedResponse); err != nil {
		t.Fatalf("client read: %v", err)
	}

	if string(receivedResponse) != string(response) {
		t.Fatalf(
			"unexpected client payload: got %q want %q",
			string(receivedResponse),
			string(response),
		)
	}

	// BirdProxy should also propagate upstream FIN back toward client.
	_ = client.SetReadDeadline(
		time.Now().Add(2 * time.Second),
	)

	n, err = client.Read(buffer)

	if n != 0 || err != io.EOF {
		t.Fatalf(
			"expected client EOF after upstream half-close: n=%d err=%v",
			n,
			err,
		)
	}

	// The relay itself must terminate.
	select {
	case err := <-relayResult:
		if err != nil {
			t.Fatalf("relay returned error: %v", err)
		}

	case <-time.After(2 * time.Second):
		t.Fatal("relay did not terminate")
	}
}
