// Command amqpclient is std/amqptest's interop peer (decision 0769 item
// 1, task #874): github.com/Azure/go-amqp v1.7.0's client, a real AMQP 1.0
// client library, against the broker std/amqptest serves.
//
//	amqpclient ADDR QUEUE N SEED
//
// dials ADDR (host:port) with SASL ANONYMOUS, sends N messages to QUEUE,
// then receives N from it with a credit of 50 and accepts each. The
// messages are drawn from SEED: bodies of 0 to 70,000 bytes (one frame and
// many), an application property each, and a message ID. Each received
// message must have a sent message's body, property and ID, each sent
// message must come back once, and the queue must then be empty (one more
// receive times out). It prints `ok N MESSAGES BYTES` or `FAIL WHY` and
// exits 1 on a failure.
package main

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"math/rand"
	"os"
	"strconv"
	"time"

	"github.com/Azure/go-amqp"
)

func main() {
	if len(os.Args) != 5 {
		fmt.Fprintln(os.Stderr, "usage: amqpclient ADDR QUEUE N SEED")
		os.Exit(2)
	}
	n, err1 := strconv.Atoi(os.Args[3])
	seed, err2 := strconv.ParseInt(os.Args[4], 10, 64)
	if err1 != nil || err2 != nil || n < 1 {
		fmt.Fprintln(os.Stderr, "amqpclient: N and SEED are numbers, N at least 1")
		os.Exit(2)
	}
	bytesSent, err := run(os.Args[1], os.Args[2], n, seed)
	if err != nil {
		fmt.Println("FAIL", err)
		os.Exit(1)
	}
	fmt.Printf("ok %d messages %d bytes\n", n, bytesSent)
}

type want struct {
	body []byte
	prop string
}

func run(addr, queue string, n int, seed int64) (int, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
	defer cancel()
	conn, err := amqp.Dial(ctx, "amqp://"+addr, &amqp.ConnOptions{SASLType: amqp.SASLTypeAnonymous()})
	if err != nil {
		return 0, fmt.Errorf("dial: %w", err)
	}
	defer conn.Close()
	sess, err := conn.NewSession(ctx, nil)
	if err != nil {
		return 0, fmt.Errorf("session: %w", err)
	}
	snd, err := sess.NewSender(ctx, queue, nil)
	if err != nil {
		return 0, fmt.Errorf("sender: %w", err)
	}
	r := rand.New(rand.NewSource(seed))
	sent := map[string]want{}
	total := 0
	for i := 0; i < n; i++ {
		size := r.Intn(200)
		switch r.Intn(10) {
		case 0:
			size = 0
		case 1:
			size = 1000 + r.Intn(70000)
		}
		body := make([]byte, size)
		r.Read(body)
		id := fmt.Sprintf("m%d", i)
		prop := fmt.Sprintf("p%d", r.Intn(1000000))
		m := amqp.NewMessage(body)
		m.Properties = &amqp.MessageProperties{MessageID: id}
		m.ApplicationProperties = map[string]any{"k": prop}
		if err := snd.Send(ctx, m, nil); err != nil {
			return 0, fmt.Errorf("send %s: %w", id, err)
		}
		sent[id] = want{body, prop}
		total += size
	}
	if err := snd.Close(ctx); err != nil {
		return 0, fmt.Errorf("close sender: %w", err)
	}
	rcv, err := sess.NewReceiver(ctx, queue, &amqp.ReceiverOptions{Credit: 50})
	if err != nil {
		return 0, fmt.Errorf("receiver: %w", err)
	}
	for i := 0; i < n; i++ {
		m, err := rcv.Receive(ctx, nil)
		if err != nil {
			return 0, fmt.Errorf("receive %d of %d: %w", i+1, n, err)
		}
		id, _ := m.Properties.MessageID.(string)
		w, ok := sent[id]
		if !ok {
			return 0, fmt.Errorf("message %q not sent or received twice", id)
		}
		delete(sent, id)
		if !bytes.Equal(m.GetData(), w.body) {
			return 0, fmt.Errorf("message %s: body of %d bytes, sent %d", id, len(m.GetData()), len(w.body))
		}
		if got, _ := m.ApplicationProperties["k"].(string); got != w.prop {
			return 0, fmt.Errorf("message %s: property %q, sent %q", id, got, w.prop)
		}
		if err := rcv.AcceptMessage(ctx, m); err != nil {
			return 0, fmt.Errorf("accept %s: %w", id, err)
		}
	}
	short, cancelShort := context.WithTimeout(ctx, 2*time.Second)
	defer cancelShort()
	if m, err := rcv.Receive(short, nil); err == nil {
		return 0, fmt.Errorf("an extra message %v after all %d", m.Properties.MessageID, n)
	} else if !errors.Is(err, context.DeadlineExceeded) {
		return 0, fmt.Errorf("the empty queue's receive: %w", err)
	}
	if err := rcv.Close(ctx); err != nil {
		return 0, fmt.Errorf("close receiver: %w", err)
	}
	if err := sess.Close(ctx); err != nil {
		return 0, fmt.Errorf("close session: %w", err)
	}
	return total, nil
}
