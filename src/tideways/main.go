// Runs the Tideways daemon inside the Lambda execution environment.
//
// Started by the runtime's bootstrap when TIDEWAYS_APIKEY is set. It:
//   - registers as an internal Lambda extension: Lambda then sends SIGTERM to the execution environment
//     and gives it 500 ms before stopping it, which lets the daemon send its last data,
//   - starts the daemon (listening on 127.0.0.1:9135, where the PHP extension sends its data),
//   - proxies the daemon's connections to Tideways, to know whether it is sending data: Bref asks for it
//     after each invocation (127.0.0.1:9138), because Lambda freezes the execution environment once the
//     invocation is over, in the middle of whatever the daemon is sending.
package main

import (
	"bytes"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"os/exec"
	"os/signal"
	"strings"
	"syscall"
	"time"
)

const (
	daemonAddress = "127.0.0.1:9135"
	proxyAddress  = "127.0.0.1:9137"
	waitAddress   = "127.0.0.1:9138"
)

func main() {
	// First, before PHP finishes its init: registering is refused once the init phase is over
	extensionID, err := registerExtension()
	if err != nil {
		// Still run the daemon: only the data of the last minute will be lost when Lambda stops
		logf("could not register as a Lambda extension, data sent during the last minute will be lost: %v", err)
	}

	go serveProxy(proxyAddress)
	go serveWait(waitAddress)

	args := []string{
		"--address=" + daemonAddress,
		// All the execution environments of a function are one server in Tideways
		"--hostname=" + envOr("AWS_LAMBDA_FUNCTION_NAME", "lambda"),
		"--proxy=http://" + proxyAddress,
		"--log-disable-heartbeats",
	}
	args = append(args, strings.Fields(os.Getenv("TIDEWAYS_DAEMON_EXTRA"))...)
	daemon := exec.Command("/usr/local/lib/tideways/tideways-daemon", args...)
	daemon.Stdout = os.Stdout
	daemon.Stderr = os.Stderr
	exited := make(chan struct{})
	if err := daemon.Start(); err != nil {
		logf("the Tideways daemon failed to start: %v", err)
		close(exited)
	} else {
		go func() {
			daemon.Wait()
			close(exited)
		}()
	}

	// Lambda sends SIGTERM to every process when it stops the execution environment: the daemon gets it too
	// and sends what it has left. Exiting would kill it (the bootstrap waits for this process).
	signals := make(chan os.Signal, 1)
	signal.Notify(signals, syscall.SIGTERM, syscall.SIGINT)
	go func() {
		<-signals
		if daemon.Process != nil {
			daemon.Process.Signal(syscall.SIGTERM)
		}
		select {
		case <-exited:
		case <-time.After(450 * time.Millisecond):
		}
		os.Exit(0)
	}()
	go func() {
		<-exited
		logf("the Tideways daemon stopped")
	}()

	// Never exit before Lambda stops the execution environment: a registered extension that exits makes
	// the init phase fail.

	// The first request must find the daemon listening, else its data is lost: the init phase is not over
	// until this extension asks for the next event
	waitForDaemon(exited)

	if extensionID != "" {
		waitForShutdown(extensionID)
	}
	select {}
}

func registerExtension() (string, error) {
	api := os.Getenv("AWS_LAMBDA_RUNTIME_API")
	if api == "" {
		return "", fmt.Errorf("AWS_LAMBDA_RUNTIME_API is not set")
	}
	// No events: an internal extension cannot receive SHUTDOWN, and we do not need INVOKE
	req, _ := http.NewRequest("POST", "http://"+api+"/2020-01-01/extension/register", bytes.NewBufferString(`{"events":[]}`))
	req.Header.Set("Lambda-Extension-Name", "bref-tideways")
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		return "", err
	}
	defer res.Body.Close()
	body, _ := io.ReadAll(res.Body)
	if res.StatusCode != 200 {
		return "", fmt.Errorf("%d %s", res.StatusCode, body)
	}
	return res.Header.Get("Lambda-Extension-Identifier"), nil
}

// Asking for the next event tells Lambda that this extension is ready. With no event registered, the
// request only returns if something goes wrong.
func waitForShutdown(extensionID string) {
	req, _ := http.NewRequest("GET", "http://"+os.Getenv("AWS_LAMBDA_RUNTIME_API")+"/2020-01-01/extension/event/next", nil)
	req.Header.Set("Lambda-Extension-Identifier", extensionID)
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		return
	}
	res.Body.Close()
}

func waitForDaemon(exited chan struct{}) {
	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) {
		select {
		case <-exited:
			return
		default:
		}
		conn, err := net.DialTimeout("tcp", daemonAddress, 50*time.Millisecond)
		if err == nil {
			conn.Close()
			return
		}
		time.Sleep(2 * time.Millisecond)
	}
	logf("the Tideways daemon is not listening after 2 seconds")
}

func envOr(name, fallback string) string {
	if value := os.Getenv(name); value != "" {
		return value
	}
	return fallback
}

func logf(format string, args ...any) {
	fmt.Fprintf(os.Stderr, "[bref-tideways] "+format+"\n", args...)
}
