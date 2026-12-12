package main

import (
	"net"
	"testing"
	"time"
)

// A server that never closes must not wedge renderClient: it hung for 67
// minutes after seed 590 because it waited on its server goroutine without
// a bound (task #2015).
func TestRenderClientReturnsWhenServerNeverCloses(t *testing.T) {
	old := afterWrite
	afterWrite = func(c net.Conn) { select {} } // the peer never closes
	defer func() { afterWrite = old }()
	start := time.Now()
	got := renderClient([]byte("HTTP/1.1 200 OK\r\nContent-Length: 0\r\n\r\n"))
	took := time.Since(start)
	if took > peerWait+2*time.Second {
		t.Fatalf("renderClient took %v with a peer that never closes, want at most %v", took, peerWait+2*time.Second)
	}
	if got != "ok s=200 b=" {
		t.Fatalf("renderClient = %q, want %q", got, "ok s=200 b=")
	}
}

func TestWaitPeerReturnsWhenDoneNeverCloses(t *testing.T) {
	done := make(chan struct{})
	start := time.Now()
	waitPeer(done)
	if took := time.Since(start); took > peerWait+time.Second {
		t.Fatalf("waitPeer took %v, want at most %v", took, peerWait+time.Second)
	}
}
