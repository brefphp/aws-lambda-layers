package main

import (
	"bufio"
	"io"
	"net"
	"net/http"
	"sync"
	"time"
)

// The daemon reaches Tideways through this HTTP CONNECT proxy. The connections are encrypted: what tells
// that a request is in flight is the direction of the traffic. Data sent to Tideways (a request) and no
// answer since then means the daemon is waiting for a response.

// Writes this small are TLS and HTTP/2 housekeeping (acknowledgements, window updates, alerts), not requests
const significantWrite = 64

type activity struct {
	mu         sync.Mutex
	inFlight   map[*tunnel]bool
	lastActive time.Time
}

var traffic = activity{inFlight: map[*tunnel]bool{}}

type tunnel struct{ _ byte } // not zero-sized: each tunnel needs its own address (map key)

func (a *activity) record(t *tunnel, toTideways bool, size int) {
	a.mu.Lock()
	defer a.mu.Unlock()
	a.lastActive = time.Now()
	if toTideways {
		if size >= significantWrite {
			a.inFlight[t] = true
		}
	} else {
		delete(a.inFlight, t)
	}
}

func (a *activity) close(t *tunnel) {
	a.mu.Lock()
	defer a.mu.Unlock()
	delete(a.inFlight, t)
	a.lastActive = time.Now()
}

// idle: no request waiting for its response, and no traffic for a few milliseconds (the daemon reads a
// response, or sends the next request)
func (a *activity) idle() bool {
	a.mu.Lock()
	defer a.mu.Unlock()
	return len(a.inFlight) == 0 && time.Since(a.lastActive) > 5*time.Millisecond
}

type recordingWriter struct {
	w          io.Writer
	t          *tunnel
	toTideways bool
}

func (w recordingWriter) Write(b []byte) (int, error) {
	traffic.record(w.t, w.toTideways, len(b))
	return w.w.Write(b)
}


func serveProxy(address string) {
	listener, err := net.Listen("tcp", address)
	if err != nil {
		logf("proxy: %v", err)
		return
	}
	for {
		conn, err := listener.Accept()
		if err != nil {
			return
		}
		go handleTunnel(conn)
	}
}

func handleTunnel(client net.Conn) {
	defer client.Close()
	reader := bufio.NewReader(client)
	req, err := http.ReadRequest(reader)
	if err != nil || req.Method != http.MethodConnect {
		io.WriteString(client, "HTTP/1.1 405 Method Not Allowed\r\n\r\n")
		return
	}
	t := &tunnel{}
	defer traffic.close(t)
	// Connecting counts as in flight
	traffic.record(t, true, significantWrite)
	server, err := net.DialTimeout("tcp", req.Host, 10*time.Second)
	if err != nil {
		logf("could not connect to %s: %v", req.Host, err)
		io.WriteString(client, "HTTP/1.1 502 Bad Gateway\r\n\r\n")
		return
	}
	defer server.Close()
	traffic.record(t, false, 0)
	io.WriteString(client, "HTTP/1.1 200 Connection Established\r\n\r\n")
	go func() {
		io.Copy(recordingWriter{server, t, true}, reader)
		server.(*net.TCPConn).CloseWrite()
	}()
	io.Copy(recordingWriter{client, t, false}, server)
}
