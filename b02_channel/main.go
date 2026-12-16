// Bug 02: blocking, message passing (channel).
// Our own small version of the Kubernetes bug in Figure 1 of the paper.
// The caller gives up after a timeout, so nobody receives the result and
// the worker waits on its send forever.
package main

import (
	"fmt"
	"time"

	"go-bugs/lab"
)

func request(ch chan string) {
	go func() {
		time.Sleep(50 * time.Millisecond) // slow work
		ch <- "result"                    // BUG shows here: no receiver left
	}()

	select {
	case r := <-ch:
		fmt.Println("got", r)
	case <-time.After(10 * time.Millisecond):
		fmt.Println("timeout, caller gave up")
	}
}

func buggy() { request(make(chan string)) }    // no buffer: send must meet a receiver
func fixed() { request(make(chan string, 1)) } // FIX: room for 1 value, send never waits

func main() { lab.Run(buggy, fixed) }
