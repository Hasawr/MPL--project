package main

import (
	"fmt"
	"runtime"
	"sync"
)

func main() {
	fmt.Println(runtime.Version(), runtime.GOOS+"/"+runtime.GOARCH, "CPUs:", runtime.NumCPU())

	counter := 0
	var wg sync.WaitGroup
	for i := 0; i < 1000; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			counter++ // unsafe: read, add, write
		}()
	}
	wg.Wait()
	fmt.Println("expected 1000, got", counter)
}
