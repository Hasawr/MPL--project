// Bug 01: blocking, shared memory (mutex).
// A goroutine locks a mutex that it already holds, so it waits for itself.
package main

import (
	"fmt"
	"sync"

	"go-bugs/lab"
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

// BUG: Deposit holds the lock and then calls Balance, which locks again.
func (a *Account) DepositBuggy(n int) {
	a.mu.Lock()
	defer a.mu.Unlock()
	a.balance += n
	fmt.Println("balance is", a.Balance())
}

// FIX: we already hold the lock, so read the field directly.
func (a *Account) DepositFixed(n int) {
	a.mu.Lock()
	defer a.mu.Unlock()
	a.balance += n
	fmt.Println("balance is", a.balance)
}

func buggy() { (&Account{}).DepositBuggy(100) }
func fixed() { (&Account{}).DepositFixed(100) }

func main() { lab.Run(buggy, fixed) }
