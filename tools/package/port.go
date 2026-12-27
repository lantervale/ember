package main

import (
	"context"
	"fmt"
	"net"
	"time"
)

const (
	firstPort = 8000
	lastPort  = 8099
)

// freePort is the first port from firstPort on that nothing answers on
// this machine. It asks by connecting: a server started on a port another
// program holds on localhost starts with no error, and the browser then
// shows the other program.
func freePort(ctx context.Context) int {
	for port := firstPort; port < lastPort; port++ {
		if !answers(ctx, port) {
			return port
		}
	}

	return lastPort
}

func answers(ctx context.Context, port int) bool {
	dialer := net.Dialer{Timeout: 200 * time.Millisecond}
	connection, err := dialer.DialContext(ctx, "tcp", fmt.Sprintf("localhost:%d", port))
	if err != nil {
		return false
	}
	_ = connection.Close()

	return true
}
