package main

import (
	"fmt"

	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

type T struct{ n int }

func (t T) String() string {defer rt.P("fixture.go:11:12 T.String")()
	rt.T(10)
	return "T"
}

func fixture() {defer rt.P("fixture.go:16:6 fixture")()
	rt.T(1)
	t := T{1}
	a := fmt.Sprint(t)
	b := fmt.Sprintf("%v", t)
	rt.T(2)
	_, _ = a, b
}
