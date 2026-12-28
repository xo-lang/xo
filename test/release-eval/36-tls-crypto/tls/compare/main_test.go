package main

import (
	"testing"
	"time"
)

func TestServerLineConsumesOnPortReuse(t *testing.T) {
	s := newServer()
	const remote = "127.0.0.1:45123"
	s.put(remote, "OK first")
	if got := s.line(remote, time.Second); got != "OK first" {
		t.Fatalf("first line = %q, want %q", got, "OK first")
	}
	// Reusing the same ephemeral port must wait for the second handshake's
	// line instead of returning the stale first line.
	done := make(chan string, 1)
	go func() {
		done <- s.line(remote, time.Second)
	}()
	time.Sleep(20 * time.Millisecond)
	select {
	case got := <-done:
		t.Fatalf("second line returned stale result before second put: %q", got)
	default:
	}
	s.put(remote, "ERR 00 Other")
	if got := <-done; got != "ERR 00 Other" {
		t.Fatalf("second line = %q, want %q", got, "ERR 00 Other")
	}
}
