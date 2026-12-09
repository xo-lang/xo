package main

import "testing"

// TestTimingDiff: only a deadline is retried (task #1863); a verdict
// difference (another curve, an error text) never is.
func TestTimingDiff(t *testing.T) {
	ok := "0.0 client OK v=772 cs=4865 curve=4588 | server OK v=772 cs=4865 curve=4588"
	for _, c := range []struct {
		name string
		x    string
		want bool
	}{
		{"same lines", ok, false},
		{"another curve", "0.0 client OK v=772 cs=4865 curve=29 | server OK v=772 cs=4865 curve=29", false},
		{"another error text", `0.0 client ERR remote error: tls: handshake failure Other | server ERR "tls: no curve" Other`, false},
		{"the server's line not seen", "0.0 client OK v=772 cs=4865 curve=4588 | server NOLINE", true},
		{"a handshake timeout", "0.0 client ERR read tcp 127.0.0.1:1->127.0.0.1:2: i/o timeout Other | server NOLINE", true},
		{"a deadline", "0.0 client ERR context deadline exceeded Other | server OK", true},
		{"a dial failure", "0.0 client DIAL dial tcp: connection refused | server ", true},
	} {
		if got := timingDiff([]string{ok}, []string{c.x}); got != c.want {
			t.Errorf("%s: timingDiff = %t, want %t", c.name, got, c.want)
		}
	}
}
