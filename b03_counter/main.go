// Bug 03: non-blocking, shared memory. A classic data race:
// many goroutines change one variable with no lock.
package main

import (
	"fmt"
	"os"
	"sync"
)

func main() {
	fixed := len(os.Args) > 1 && os.Args[1] == "fixed"
	var mu sync.Mutex
	var wg sync.WaitGroup
	counter := 0
	for i := 0; i < 1000; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if fixed { // FIX: one goroutine at a time
				mu.Lock()
				defer mu.Unlock()
			}
			counter++ // BUG without the lock: read, add, write
		}()
	}
	wg.Wait()
	if counter == 1000 {
		fmt.Println("OK counter =", counter)
	} else {
		fmt.Println("WRONG counter =", counter, "expected 1000")
	}
}
