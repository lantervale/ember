package main

import (
	"context"
	"fmt"
	"net"
	"testing"
)

func TestThePortToTryAPageOnIsOneNothingAnswers(t *testing.T) {
	port := freePort(t.Context())
	if answers(t.Context(), port) {
		t.Fatalf("something answers on %d", port)
	}

	var config net.ListenConfig
	taken, err := config.Listen(context.Background(), "tcp", fmt.Sprintf("127.0.0.1:%d", port))
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = taken.Close() }()

	if next := freePort(t.Context()); next <= port {
		t.Fatalf("%d is taken, and it gives %d", port, next)
	}
}
