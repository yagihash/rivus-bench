package main

import rt "github.com/yagihash/rivus-bench/harness/rt/go"

type T struct{ n int }

func (t T) Get() int {rt.P("fixture.go:7:12 T.Get")
	rt.T(5)
	return t.n
}

func (t *T) Set(n int) {rt.P("fixture.go:12:13 T.Set")
	rt.T(6)
	t.n = n
}

func fixture() {rt.P("fixture.go:17:6 fixture")
	rt.T(1)
	p := &T{1}
	if rt.D() {
		(*p).Set(2)
	}
	// (*p).Get() and (p.Get)() are the same calls as p.Get().
	n := (*p).Get()
	rt.T(10 + n)
	m := (p.Get)()
	rt.T(10 + m)
	rt.T(9)
}
