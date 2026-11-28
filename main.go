// Command xr-go-app calls xrlib (repo xr-go-lib): 3 call sites, 1 func value.
package main

import (
	"fmt"

	"github.com/nothariharan/xr-go-lib/xrlib"
)

func run(name string) string { return xrlib.Concat(xrlib.Greet(name), "!") }

func loud(name string) string {
	f := xrlib.Shout
	return f(xrlib.Greet(name))
}

func main() { fmt.Println(run("x"), loud("y")) }
