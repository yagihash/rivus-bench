package main

import (
	"fmt"

	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

type F struct{ n int }

// Format is the fmt.Formatter method: fmt calls it for every verb, before String and Error.
func (f F) Format(s fmt.State, verb rune) {rt.P("fixture.go:12:12 F.Format")
	rt.T(10)
	if rt.D() {
		rt.T(11)
		fmt.Fprint(s, "f1")
		return
	}
	rt.T(12)
	fmt.Fprint(s, "f")
}

func (f F) String() string {rt.P("fixture.go:23:12 F.String")
	rt.T(20)
	return "never called: Format wins"
}

func fixture() {rt.P("fixture.go:28:6 fixture")
	rt.T(1)
	f := F{1}
	a := fmt.Sprint(f)
	b := fmt.Sprintf("%d", f)
	rt.T(2)
	_, _ = a, b
}
