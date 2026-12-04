package main

import rt "github.com/yagihash/rivus-bench/harness/rt/go"

func inc(n int) int {rt.P("fixture.go:5:6 inc")
	rt.T(10)
	return n + 1
}

func dbl(n int) int {rt.P("fixture.go:10:6 dbl")
	rt.T(20)
	return n * 2
}

type Acc struct{ n int }

func (a Acc) Add(m int) int {rt.P("fixture.go:17:14 Acc.Add")
	rt.T(40)
	return a.n + m
}

func (a *Acc) Bump(m int) int {rt.P("fixture.go:22:15 Acc.Bump")
	rt.T(41)
	a.n += m
	return a.n
}

// A method value binds its receiver where it is written: a.Add copies a then, so the
// later change of a.n does not reach it. a.Bump binds &a.
func fixture() {rt.P("fixture.go:30:6 fixture")
	rt.T(1)
	a := Acc{1}
	var f func(int) int = a.Add
	if rt.D() {
		f = a.Bump
	}
	a.n = 5
	rt.T(2)
	r := f(1)
	_ = r
	rt.T(9)
}
