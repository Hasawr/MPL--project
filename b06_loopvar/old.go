//go:build go1.21

package main

import "sync"

func oldLoop() []int {
	out := make([]int, 5)
	slot := make(chan int, 5) // gives each goroutine its own place in out
	var wg sync.WaitGroup
	for i := 17; i <= 21; i++ {
		slot <- i - 17
		wg.Add(1)
		go func() {
			defer wg.Done()
			out[<-slot] = i // which i does this goroutine see?
		}()
	}
	wg.Wait()
	return out
}
