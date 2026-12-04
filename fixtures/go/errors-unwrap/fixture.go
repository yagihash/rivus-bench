package main

import (
	"errors"

	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

type Outer struct{ inner error }

func (Outer) Error() string {rt.P("fixture.go:11:14 Outer.Error")
	return "outer"
}

func (o Outer) Unwrap() error {rt.P("fixture.go:15:16 Outer.Unwrap")
	rt.T(10)
	if rt.D() {
		rt.T(11)
		return nil
	}
	rt.T(12)
	return o.inner
}

func fixture() {rt.P("fixture.go:25:6 fixture")
	rt.T(1)
	err := Outer{Outer{nil}}
	u := errors.Unwrap(err)
	rt.T(2)
	_ = u
}
