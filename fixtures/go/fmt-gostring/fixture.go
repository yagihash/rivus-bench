package main

import (
	"fmt"

	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

type G struct{ n int }

// GoString is the fmt.GoStringer method: fmt calls it for %#v only.
func (g G) GoString() string {rt.P("fixture.go:12:12 G.GoString")
	rt.T(10)
	if rt.D() {
		rt.T(11)
		return "G1"
	}
	rt.T(12)
	return "G"
}

func fixture() {rt.P("fixture.go:22:6 fixture")
	rt.T(1)
	g := G{1}
	a := fmt.Sprintf("%#v", g)
	b := fmt.Sprintf("%v", g)
	rt.T(2)
	_, _ = a, b
}
