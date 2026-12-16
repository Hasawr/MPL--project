// Bug 04: non-blocking, shared memory. Every access is locked, so there is
// no data race, but the check and the change are two separate steps.
package main

import (
	"fmt"
	"os"
	"sync"
	"time"
)

type Account struct {
	mu      sync.Mutex
	balance int
}

func (a *Account) Balance() int {
	a.mu.Lock()
	defer a.mu.Unlock()
	return a.balance
}

func (a *Account) Add(n int) {
	a.mu.Lock()
	defer a.mu.Unlock()
	a.balance += n
}

// BUG: another goroutine can withdraw between the check and the change.
func (a *Account) WithdrawBuggy(n int) {
	if a.Balance() >= n {
		time.Sleep(time.Millisecond) // pause: makes the gap wide enough to see
		a.Add(-n)
	}
}

// FIX: hold the lock for the check and the change together.
func (a *Account) WithdrawFixed(n int) {
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.balance >= n {
		a.balance -= n
	}
}

func main() {
	fixed := len(os.Args) > 1 && os.Args[1] == "fixed"
	acc := &Account{balance: 100}
	var wg sync.WaitGroup
	for i := 0; i < 10; i++ { // 10 people try to take the same 100
		wg.Add(1)
		go func() {
			defer wg.Done()
			if fixed {
				acc.WithdrawFixed(100)
			} else {
				acc.WithdrawBuggy(100)
			}
		}()
	}
	wg.Wait()
	if b := acc.Balance(); b == 0 {
		fmt.Println("OK balance =", b)
	} else {
		fmt.Println("WRONG balance =", b, "expected 0")
	}
}
