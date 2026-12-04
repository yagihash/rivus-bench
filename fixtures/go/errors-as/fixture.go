package main

import (
	"errors"

	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

type Base struct{}

func (Base) Error() string {rt.P("fixture.go:11:13 Base.Error")
	return "base"
}

type Outer struct{ inner error }

func (Outer) Error() string {rt.P("fixture.go:17:14 Outer.Error")
	return "outer"
}

// As is called by errors.As for every error of the chain before Unwrap is.
func (o Outer) As(target any) bool {rt.P("fixture.go:22:16 Outer.As")
	rt.T(10)
	if rt.D() {
		rt.T(11)
		return true
	}
	rt.T(12)
	return false
}

func (o Outer) Unwrap() error {rt.P("fixture.go:32:16 Outer.Unwrap")
	rt.T(13)
	return o.inner
}

func fixture() {rt.P("fixture.go:37:6 fixture")
	rt.T(1)
	err := Outer{Base{}}
	var b Base
	ok := errors.As(err, &b)
	rt.T(2)
	_ = ok
}
