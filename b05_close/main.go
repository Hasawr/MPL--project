// Bug 05: non-blocking, message passing. Two goroutines can both see an open
// channel and both close it. Closing a closed channel crashes the program.
package main

import (
	"fmt"
	"os"
	"sync"
	"time"
)

func main() {
	fixed := len(os.Args) > 1 && os.Args[1] == "fixed"
	done := make(chan struct{})
	var once sync.Once
	var wg sync.WaitGroup
	for i := 0; i < 10; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if fixed {
				once.Do(func() { close(done) }) // FIX: only the first call closes
				return
			}
			select {
			case <-done:
				// already closed, nothing to do
			default:
				time.Sleep(time.Millisecond) // pause: makes the gap wide enough to see
				close(done)                  // BUG: someone else may close it first
			}
		}()
	}
	wg.Wait()
	fmt.Println("OK channel closed once")
}
