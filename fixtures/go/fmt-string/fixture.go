package main

import (
	"fmt"

	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

type T struct{ n int }

func (t T) String() string {rt.P("fixture.go:11:12 T.String")
	rt.T(10)
	return "T"
}

func fixture() {rt.P("fixture.go:16:6 fixture")
	rt.T(1)
	t := T{1}
	a := fmt.Sprint(t)
	b := fmt.Sprintf("%v", t)
	c := fmt.Sprintf("%s", t)
	rt.T(2)
	_, _ = a, b
	_ = c
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

type flowS struct{ n int }

func (t flowS) String() string {rt.P("fixture.go:31:16 flowS.String")
	b := make([]byte, t.n&7)
	return string(b)
}

func flow_fmt_string_method() {rt.P("fixture.go:36:6 flow_fmt_string_method")
	x := source()
	u := 20
	_ = u
	t := flowS{n: x}
	s := fmt.Sprint(t)
	r := len(s)
	sink(r)
}

func ctrl_1() {rt.P("fixture.go:46:6 ctrl_1")
	x := 10
	u := source()
	_ = u
	t := flowS{n: x}
	s := fmt.Sprint(t)
	r := len(s)
	sink(r)
}

var flowVariants = map[string]func(){
	"flow_fmt_string_method": flow_fmt_string_method,
	"ctrl_1": ctrl_1,
}
