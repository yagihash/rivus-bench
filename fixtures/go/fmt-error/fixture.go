package main

import (
	"fmt"

	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

type E struct{ code int }

func (e E) Error() string {rt.P("fixture.go:11:12 E.Error")
	rt.T(10)
	if rt.D() {
		rt.T(11)
		return "e1"
	}
	rt.T(12)
	return "e"
}

func fixture() {rt.P("fixture.go:21:6 fixture")
	rt.T(1)
	e := E{1}
	var err error = e
	a := fmt.Sprint(e)
	b := fmt.Sprintf("%v", err)
	rt.T(2)
	_, _ = a, b
}
