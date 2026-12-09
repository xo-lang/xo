//go:build !linux

package main

import (
	"fmt"
	"os"
)

func main() {
	fmt.Fprintln(os.Stderr, "proctime: linux only (it reads /proc); run it on an offload host through offload.sh")
	os.Exit(2)
}
