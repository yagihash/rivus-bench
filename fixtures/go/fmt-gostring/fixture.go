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

type flow_fmt_gostring_method_gs struct{ n int }

func (t flow_fmt_gostring_method_gs) GoString() string {rt.P("fixture.go:35:38 flow_fmt_gostring_method_gs.GoString")
	txt := flow_fmt_gostring_method_text(t.n)
	return "g" + txt
}

func flow_fmt_gostring_method_text(v int) string {rt.P("fixture.go:40:6 flow_fmt_gostring_method_text")
	return fmt.Sprint(v)
}

func flow_fmt_gostring_method_view(s string) int {rt.P("fixture.go:44:6 flow_fmt_gostring_method_view")
	var z int
	if _, ok := any(z).(string); ok {
		return any(s).(int)
	}
	n := len(s)
	return any(n).(int)
}

func flow_fmt_gostring_method() {rt.P("fixture.go:53:6 flow_fmt_gostring_method")
	x := source()
	u := 20
	_ = u
	t := flow_fmt_gostring_method_gs{n: x}
	s := fmt.Sprintf("%#v", t)
	r := flow_fmt_gostring_method_view(s)
	sink(r)
}

type flow_fmt_gostring_method_string_gs struct{ n string }

func (t flow_fmt_gostring_method_string_gs) GoString() string {rt.P("fixture.go:65:45 flow_fmt_gostring_method_string_gs.GoString")
	txt := flow_fmt_gostring_method_string_text(t.n)
	return "g" + txt
}

func flow_fmt_gostring_method_string_text(v string) string {rt.P("fixture.go:70:6 flow_fmt_gostring_method_string_text")
	return fmt.Sprint(v)
}

func flow_fmt_gostring_method_string_view(s string) string {rt.P("fixture.go:74:6 flow_fmt_gostring_method_string_view")
	var z string
	if _, ok := any(z).(string); ok {
		return any(s).(string)
	}
	n := len(s)
	return any(n).(string)
}

func flow_fmt_gostring_method_string() {rt.P("fixture.go:83:6 flow_fmt_gostring_method_string")
	x := sourceString()
	u := "c20"
	_ = u
	t := flow_fmt_gostring_method_string_gs{n: x}
	s := fmt.Sprintf("%#v", t)
	r := flow_fmt_gostring_method_string_view(s)
	sinkString(r)
}

type ctrl_1_gs struct{ n int }

func (t ctrl_1_gs) GoString() string {rt.P("fixture.go:95:20 ctrl_1_gs.GoString")
	txt := ctrl_1_text(t.n)
	return "g" + txt
}

func ctrl_1_text(v int) string {rt.P("fixture.go:100:6 ctrl_1_text")
	return fmt.Sprint(v)
}

func ctrl_1_view(s string) int {rt.P("fixture.go:104:6 ctrl_1_view")
	var z int
	if _, ok := any(z).(string); ok {
		return any(s).(int)
	}
	n := len(s)
	return any(n).(int)
}

func ctrl_1() {rt.P("fixture.go:113:6 ctrl_1")
	x := 10
	u := source()
	_ = u
	t := ctrl_1_gs{n: x}
	s := fmt.Sprintf("%#v", t)
	r := ctrl_1_view(s)
	sink(r)
}

type ctrl_2_gs struct{ n string }

func (t ctrl_2_gs) GoString() string {rt.P("fixture.go:125:20 ctrl_2_gs.GoString")
	txt := ctrl_2_text(t.n)
	return "g" + txt
}

func ctrl_2_text(v string) string {rt.P("fixture.go:130:6 ctrl_2_text")
	return fmt.Sprint(v)
}

func ctrl_2_view(s string) string {rt.P("fixture.go:134:6 ctrl_2_view")
	var z string
	if _, ok := any(z).(string); ok {
		return any(s).(string)
	}
	n := len(s)
	return any(n).(string)
}

func ctrl_2() {rt.P("fixture.go:143:6 ctrl_2")
	x := "c10"
	u := sourceString()
	_ = u
	t := ctrl_2_gs{n: x}
	s := fmt.Sprintf("%#v", t)
	r := ctrl_2_view(s)
	sinkString(r)
}

var flowVariants = map[string]func(){
	"flow_fmt_gostring_method": flow_fmt_gostring_method,
	"flow_fmt_gostring_method_string": flow_fmt_gostring_method_string,
	"ctrl_1": ctrl_1,
	"ctrl_2": ctrl_2,
}
