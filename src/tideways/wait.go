package main

import (
	"net"
	"sync"
	"time"
)

// Bref connects here at the end of each invocation: the connection is closed once the daemon has nothing
// in flight. Lambda freezes the execution environment when the invocation ends: a request frozen halfway
// usually fails, and its data reaches Tideways minutes later at best.

const maxWait = time.Second

var (
	backoffMu    sync.Mutex
	backoffUntil time.Time
)

func serveWait(address string) {
	listener, err := net.Listen("tcp", address)
	if err != nil {
		logf("wait: %v", err)
		return
	}
	for {
		conn, err := listener.Accept()
		if err != nil {
			return
		}
		go func() {
			defer conn.Close()
			waitUntilIdle()
		}()
	}
}

func waitUntilIdle() {
	backoffMu.Lock()
	skip := time.Now().Before(backoffUntil)
	backoffMu.Unlock()
	if skip {
		return
	}
	// The daemon may still be handling the data PHP sent at the end of the request
	time.Sleep(2 * time.Millisecond)
	start := time.Now()
	for !traffic.idle() {
		if time.Since(start) > maxWait {
			// Tideways is slow or unreachable (e.g. a VPC without internet access): do not make every
			// invocation wait, the daemon retries on its own
			backoffMu.Lock()
			backoffUntil = time.Now().Add(time.Minute)
			backoffMu.Unlock()
			logf("the Tideways daemon is still sending data after %s, not waiting for it for one minute", maxWait)
			return
		}
		time.Sleep(time.Millisecond)
	}
}
