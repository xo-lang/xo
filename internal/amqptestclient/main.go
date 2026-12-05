// Command amqptestclient is the go-amqp v1.7.0 client of task #1445's
// std/amqptest interop test: it dials the Xo broker, sends one message
// with one application property, receives it, settles as asked and
// receives once more. Its lines are the transcript the script promises:
//
//	send ok
//	recv <body>
//	[count <n>]
//	settle <accept|release|reject>
//	recv2 <body|none>
//
// An error is a line "X err: <text>"; go-amqp's text may carry its own
// details, so a line not matching the script is a broker bug.
package main

import (
	"context"
	"flag"
	"fmt"
	"os"
	"time"

	"github.com/Azure/go-amqp"
)

func main() {
	addr := flag.String("addr", "", "the broker's host:port")
	queue := flag.String("queue", "q", "the queue's name")
	body := flag.String("body", "", "the message body")
	settle := flag.String("settle", "accept", "accept, release or reject")
	flag.Parse()
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	conn, err := amqp.Dial(ctx, "amqp://"+*addr, nil)
	if err != nil {
		fmt.Println("dial err: " + err.Error())
		os.Exit(0)
	}
	defer conn.Close()
	sess, err := conn.NewSession(ctx, nil)
	if err != nil {
		fmt.Println("session err: " + err.Error())
		os.Exit(0)
	}
	sender, err := sess.NewSender(ctx, *queue, nil)
	if err != nil {
		fmt.Println("sender err: " + err.Error())
		os.Exit(0)
	}
	msg := amqp.NewMessage([]byte(*body))
	msg.ApplicationProperties = map[string]any{"k": "v"}
	if err := sender.Send(ctx, msg, nil); err != nil {
		fmt.Println("send err: " + err.Error())
		os.Exit(0)
	}
	sender.Close(ctx)
	fmt.Println("send ok")
	recv, err := sess.NewReceiver(ctx, *queue, nil)
	if err != nil {
		fmt.Println("receiver err: " + err.Error())
		os.Exit(0)
	}
	defer recv.Close(ctx)
	rctx, rcancel := context.WithTimeout(ctx, 500*time.Millisecond)
	got, err := recv.Receive(rctx, nil)
	rcancel()
	if err != nil {
		fmt.Println("recv none: " + err.Error())
		os.Exit(0)
	}
	fmt.Println("recv " + string(got.GetData()))
	if got.Header != nil {
		fmt.Printf("count %d\n", got.Header.DeliveryCount)
	}
	switch *settle {
	case "release":
		err = recv.ReleaseMessage(ctx, got)
	case "reject":
		err = recv.RejectMessage(ctx, got, nil)
	default:
		err = recv.AcceptMessage(ctx, got)
	}
	if err != nil {
		fmt.Println("settle err: " + err.Error())
		os.Exit(0)
	}
	fmt.Println("settle " + *settle)
	rctx2, rcancel2 := context.WithTimeout(ctx, 500*time.Millisecond)
	got2, err2 := recv.Receive(rctx2, nil)
	rcancel2()
	if err2 != nil {
		fmt.Println("recv2 none")
		return
	}
	fmt.Println("recv2 " + string(got2.GetData()))
}
