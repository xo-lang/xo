// Command udppeer is Go's side of std/udp's interop evidence (decision
// 0769 item 1, task #874): Go's net.ListenPacket and net.Dial against
// std/udp's peer (std/evidence/udp/interop/peer), in both roles.
//
//	udppeer serve HOST:PORT
//
// listens (port 0: any), prints `addr ADDR`, and sends each datagram back
// to its sender until one reads "quit".
//
//	udppeer client ADDR N MAX SEED
//
// sends N datagrams of 0 to MAX bytes (sizes from SEED, the edges 0, 1
// and MAX included) to an echo server at ADDR and checks each answer;
// prints `ok N BYTES`, or `FAIL WHY` and exits 1.
package main

import (
	"bytes"
	"fmt"
	"math/rand"
	"net"
	"os"
	"strconv"
	"time"
)

func main() {
	switch {
	case len(os.Args) == 3 && os.Args[1] == "serve":
		serve(os.Args[2])
	case len(os.Args) == 6 && os.Args[1] == "client":
		n, _ := strconv.Atoi(os.Args[3])
		max, _ := strconv.Atoi(os.Args[4])
		seed, _ := strconv.ParseInt(os.Args[5], 10, 64)
		total, err := client(os.Args[2], n, max, seed)
		if err != nil {
			fmt.Println("FAIL", err)
			os.Exit(1)
		}
		fmt.Printf("ok %d %d\n", n, total)
	default:
		fmt.Fprintln(os.Stderr, "usage: udppeer serve HOST:PORT | udppeer client ADDR N MAX SEED")
		os.Exit(2)
	}
}

func serve(addr string) {
	c, err := net.ListenPacket("udp", addr)
	if err != nil {
		fmt.Fprintln(os.Stderr, "listen:", err)
		os.Exit(1)
	}
	fmt.Printf("addr %s\n", c.LocalAddr())
	buf := make([]byte, 65536)
	for {
		k, from, err := c.ReadFrom(buf)
		if err != nil {
			fmt.Fprintln(os.Stderr, "read:", err)
			os.Exit(1)
		}
		if string(buf[:k]) == "quit" {
			return
		}
		if _, err := c.WriteTo(buf[:k], from); err != nil {
			fmt.Fprintln(os.Stderr, "write:", err)
			os.Exit(1)
		}
	}
}

func client(addr string, n, max int, seed int64) (int, error) {
	c, err := net.Dial("udp", addr)
	if err != nil {
		return 0, fmt.Errorf("dial: %w", err)
	}
	defer c.Close()
	r := rand.New(rand.NewSource(seed))
	buf := make([]byte, 65536)
	total := 0
	for i := 0; i < n; i++ {
		size := r.Intn(1473)
		switch {
		case i == 0:
			size = 0
		case i == 1:
			size = 1
		case i == 2:
			size = max
		case r.Intn(8) == 0:
			size = r.Intn(max + 1)
		}
		msg := make([]byte, size)
		r.Read(msg)
		if _, err := c.Write(msg); err != nil {
			return 0, fmt.Errorf("write %d: %w", i, err)
		}
		c.SetReadDeadline(time.Now().Add(10 * time.Second))
		k, err := c.Read(buf)
		if err != nil {
			return 0, fmt.Errorf("read %d: %w", i, err)
		}
		if !bytes.Equal(buf[:k], msg) {
			return 0, fmt.Errorf("datagram %d: %d bytes back for %d sent", i, k, size)
		}
		total += size
	}
	return total, nil
}
