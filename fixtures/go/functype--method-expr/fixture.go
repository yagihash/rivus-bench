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

// A method expression has the receiver as its first parameter.
func fixture() {rt.P("fixture.go:29:6 fixture")
	rt.T(1)
	a := Acc{1}
	var f func(*Acc, int) int = (*Acc).Bump
	if rt.D() {
		f = func(p *Acc, m int) int {rt.P("fixture.go:34:7 func-lit")
			rt.T(42)
			return Acc.Add(*p, m)
		}
	}
	rt.T(2)
	r := f(&a, 1)
	_ = r
	rt.T(9)
}
