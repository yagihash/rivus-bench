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

// --- value-flow variants (templates/<lang>/meaning.json) ---

type flowGS struct{ n int }

func (t flowGS) GoString() string {rt.P("fixture.go:35:17 flowGS.GoString")
	b := make([]byte, t.n&7)
	return string(b)
}

func flow_fmt_gostring_method() {rt.P("fixture.go:40:6 flow_fmt_gostring_method")
	x := source()
	u := 20
	_ = u
	t := flowGS{n: x}
	s := fmt.Sprintf("%#v", t)
	r := len(s)
	sink(r)
}

func ctrl_1() {rt.P("fixture.go:50:6 ctrl_1")
	x := 10
	u := source()
	_ = u
	t := flowGS{n: x}
	s := fmt.Sprintf("%#v", t)
	r := len(s)
	sink(r)
}

var flowVariants = map[string]func(){
	"flow_fmt_gostring_method": flow_fmt_gostring_method,
	"ctrl_1": ctrl_1,
}
