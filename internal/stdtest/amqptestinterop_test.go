package stdtest

// An interop check of std/amqptest's wire side (task #1445): a go-amqp
// v1.7.0 client (std/amqp's reference, internal/amqptestclient, its own
// module as the main one has no dependencies) dials the in-process
// broker that scripts/amqptestserve runs on a loopback port, sends a
// message, and receives it back with each settle mode. The expected
// transcript comes from the script: accept deletes the message (the next
// receive waits), release gives it back counted (delivery count 1),
// reject dead letters it (the next receive waits). A go-amqp error or a
// wrong delivery is a broker bug. This is an interop test rather than a
// differential and it uses real sockets, so it lives here and not under
// xo test's --fuzz.
//
//   XO_AMQPTESTINTEROP_N (default 12), _SHOW (10: differing cases printed)

import (
	"bufio"
	"bytes"
	"fmt"
	"math/rand"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/xo-lang/xo/internal/testtmp"
	"github.com/xo-lang/xo/internal/xotool"
)

var amqptestSettle = []string{"accept", "release", "reject"}

func amqptestBuild(t *testing.T) (string, string) {
	t.Helper()
	root, err := xotool.Root()
	if err != nil {
		t.Fatal(err)
	}
	xo, err := xotool.Path()
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	broker := filepath.Join(dir, "amqptestserve")
	xb := testtmp.Guard(exec.Command(xo, "build", "-o", broker, filepath.Join(root, "scripts", "amqptestserve", "xo")))
	xb.Env = append(os.Environ(), "XO_STD="+filepath.Join(root, "std"))
	if out, err := xb.CombinedOutput(); err != nil {
		t.Fatalf("build scripts/amqptestserve/xo: %v\n%s", err, out)
	}
	client := filepath.Join(dir, "amqptestclient")
	cb := testtmp.Guard(exec.Command("go", "build", "-o", client, "."))
	cb.Dir = filepath.Join(root, "internal", "amqptestclient")
	if out, err := cb.CombinedOutput(); err != nil {
		t.Fatalf("build internal/amqptestclient: %v\n%s", err, out)
	}
	return broker, client
}

// amqptestServer starts the broker and returns its address and a stop
// function that closes it and waits for it to end.
func amqptestServer(t *testing.T, bin, queue string) (string, func()) {
	t.Helper()
	cmd := testtmp.Guard(exec.Command(bin))
	stdin, err := cmd.StdinPipe()
	if err != nil {
		t.Fatal(err)
	}
	out, err := cmd.StdoutPipe()
	if err != nil {
		t.Fatal(err)
	}
	var errb strings.Builder
	cmd.Stderr = &errb
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	if _, err := fmt.Fprintln(stdin, queue); err != nil {
		t.Fatal(err)
	}
	sc := bufio.NewScanner(out)
	if !sc.Scan() {
		t.Fatalf("amqptestserve printed no addr: %v %s", sc.Err(), errb.String())
	}
	line := sc.Text()
	if !strings.HasPrefix(line, "addr ") {
		t.Fatalf("amqptestserve: %q (stderr %s)", line, errb.String())
	}
	stop := func() {
		stdin.Close()
		done := make(chan struct{})
		go func() { cmd.Wait(); close(done) }()
		select {
		case <-done:
		case <-time.After(10 * time.Second):
			cmd.Process.Kill()
			<-done
			t.Errorf("amqptestserve did not stop (stderr %s)", errb.String())
		}
	}
	return strings.TrimPrefix(line, "addr "), stop
}

// amqptestDrive runs the client once; its stdout lines are the
// transcript.
func amqptestDrive(t *testing.T, client, addr, queue, body, settle string) []string {
	t.Helper()
	cmd := testtmp.Guard(exec.Command(client, "-addr", addr, "-queue", queue, "-body", body, "-settle", settle))
	var out, errb bytes.Buffer
	cmd.Stdout, cmd.Stderr = &out, &errb
	if err := cmd.Run(); err != nil {
		t.Fatalf("amqptestclient: %v\n%s", err, errb.String())
	}
	var lines []string
	for _, l := range strings.Split(strings.TrimSuffix(out.String(), "\n"), "\n") {
		if l != "" {
			lines = append(lines, l)
		}
	}
	return lines
}

func TestAmqptestInterop(t *testing.T) {
	if testing.Short() {
		t.Skip("the amqptest interop builds the Xo broker and uses sockets")
	}
	broker, client := amqptestBuild(t)
	n := envInt(t, "XO_AMQPTESTINTEROP_N", 12)
	show := envInt(t, "XO_AMQPTESTINTEROP_SHOW", 10)
	r := rand.New(rand.NewSource(7))
	bad := 0
	for i := 0; i < n; i++ {
		body := fmt.Sprintf("msg-%d-%x", i, r.Uint32())
		settle := amqptestSettle[i%len(amqptestSettle)]
		queue := "q"
		addr, stop := amqptestServer(t, broker, queue)
		got := amqptestDrive(t, client, addr, queue, body, settle)
		stop()
		want := []string{"send ok", "recv " + body}
		if settle == "release" {
			want = append(want, "count 0", "settle "+settle, "recv2 "+body)
		} else {
			want = append(want, "count 0", "settle "+settle, "recv2 none")
		}
		if strings.Join(got, "\n") != strings.Join(want, "\n") {
			bad++
			if bad <= show {
				t.Errorf("case %d (%s):\n got: %v\nwant: %v", i, settle, got, want)
			}
		}
	}
	if bad > 0 {
		t.Fatalf("%d of %d cases differ", bad, n)
	}
}
