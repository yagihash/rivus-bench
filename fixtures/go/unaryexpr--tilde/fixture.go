package main

import rt "github.com/yagihash/rivus-bench/harness/rt/go"

// The unary operator rows. The operator is ~ (the lexeme of the row's variant).

// Number is satisfied by every type whose underlying type is int, not by int only.
type Number interface {
	~int
}

type MyInt int

func double[T Number](x T) T {rt.P("fixture.go:14:6 double")
	rt.T(5)
	return x + x
}

func fixture() {rt.P("fixture.go:19:6 fixture")
	rt.T(1)
	// ~int in the constraint lets the call take a MyInt.
	a := 3
	if rt.D() {
		a = 4
	}
	m := MyInt(a)
	r := double(m)
	rt.T(100 + int(r))
	rt.T(9)
}
