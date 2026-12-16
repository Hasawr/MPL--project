// Package lab runs one bug in two situations.
//
//	solo:    the bug is the only thing in the program
//	service: the bug runs in the background while main keeps working,
//	         like one stuck request inside a live server
package lab

import (
	"bytes"
	"fmt"
	"os"
	"runtime"
	"runtime/pprof"
	"time"
)

func Run(buggy, fixed func()) {
	if len(os.Args) != 3 {
		fmt.Println("usage: program buggy|fixed solo|service")
		os.Exit(1)
	}
	version, mode := os.Args[1], os.Args[2]
	body := buggy
	if version == "fixed" {
		body = fixed
	}
	fmt.Println(runtime.Version(), "| version:", version, "| mode:", mode)

	if mode == "solo" {
		body()
		fmt.Println("program ended normally")
		return
	}

	go body()
	for i := 1; i <= 3; i++ { // main stays alive, like a server
		time.Sleep(100 * time.Millisecond)
		fmt.Println("service: still answering", i)
	}
	fmt.Println("goroutines alive (1 = only main):", runtime.NumGoroutine())
	leakReport()
}

// leakReport uses the goroutineleak profile (Go 1.27 or newer).
func leakReport() {
	p := pprof.Lookup("goroutineleak")
	if p == nil {
		fmt.Println("leak profile: not available in this Go version")
		return
	}
	var out bytes.Buffer
	if err := p.WriteTo(&out, 1); err != nil {
		fmt.Println("leak profile error:", err)
		return
	}
	fmt.Println("--- leak profile ---")
	fmt.Print(out.String())
}
