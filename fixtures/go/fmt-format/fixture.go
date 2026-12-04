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

// --- value-flow variants (templates/<lang>/meaning.json) ---

type flowF struct{ n int }

func (t flowF) Format(f fmt.State, verb rune) {rt.P("fixture.go:41:16 flowF.Format")
	b := make([]byte, t.n&7)
	f.Write(b)
}

func flow_fmt_format_method() {rt.P("fixture.go:46:6 flow_fmt_format_method")
	x := source()
	u := 20
	_ = u
	t := flowF{n: x}
	s := fmt.Sprint(t)
	r := len(s)
	sink(r)
}

func ctrl_1() {rt.P("fixture.go:56:6 ctrl_1")
	x := 10
	u := source()
	_ = u
	t := flowF{n: x}
	s := fmt.Sprint(t)
	r := len(s)
	sink(r)
}

var flowVariants = map[string]func(){
	"flow_fmt_format_method": flow_fmt_format_method,
	"ctrl_1": ctrl_1,
}
