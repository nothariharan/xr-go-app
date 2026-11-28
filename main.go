// Command xr-go-app calls xrlib (repo xr-go-lib): update test U: Concat call removed, tail added.
package main

import (
	"fmt"

	"github.com/nothariharan/xr-go-lib/xrlib"
)

func run(name string) string { return xrlib.Greet(name) + "!" }

func tail() string { return xrlib.Shout("t") }

func loud(name string) string {
	f := xrlib.Shout
	return f(xrlib.Greet(name))
}

func main() { fmt.Println(run("x"), loud("y"), tail()) }
