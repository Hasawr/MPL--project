// Bug 06: non-blocking, shared memory through an anonymous function.
// old.go and new.go hold the same loop. Only the language version differs.
// Go 1.21: one shared i for the whole loop. Go 1.22+: a new i each round.
package main

import (
	"fmt"
	"os"
)

func main() {
	collect := oldLoop
	if len(os.Args) > 1 && os.Args[1] == "fixed" {
		collect = newLoop
	}
	seen := map[int]bool{}
	for _, v := range collect() {
		seen[v] = true
	}
	if len(seen) == 5 {
		fmt.Println("OK saw 5 different values")
	} else {
		fmt.Println("WRONG saw only", len(seen), "different values, expected 5")
	}
}
