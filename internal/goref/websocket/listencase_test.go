package main

import "testing"

// TestListenCaseReusesPort: a case listens on the port the case before it
// closed, so a property row holds one port, not one per case (task #2038).
func TestListenCaseReusesPort(t *testing.T) {
	l, err := listenCase()
	if err != nil {
		t.Fatal(err)
	}
	first := l.Addr().String()
	l.Close()
	for i := 0; i < 3; i++ {
		l, err = listenCase()
		if err != nil {
			t.Fatal(err)
		}
		if got := l.Addr().String(); got != first {
			t.Fatalf("case %d listened on %s, want %s (the port the case before closed)", i+2, got, first)
		}
		l.Close()
	}
}
