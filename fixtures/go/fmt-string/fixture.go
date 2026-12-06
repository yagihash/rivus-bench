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

type flow_fmt_string_method_s struct{ n int }

func (t flow_fmt_string_method_s) String() string {rt.P("fixture.go:31:35 flow_fmt_string_method_s.String")
	txt := flow_fmt_string_method_text(t.n)
	return "s" + txt
}

func flow_fmt_string_method_text(v int) string {rt.P("fixture.go:36:6 flow_fmt_string_method_text")
	return fmt.Sprint(v)
}

func flow_fmt_string_method_view(s string) int {rt.P("fixture.go:40:6 flow_fmt_string_method_view")
	var z int
	if _, ok := any(z).(string); ok {
		return any(s).(int)
	}
	n := len(s)
	return any(n).(int)
}

func flow_fmt_string_method() {rt.P("fixture.go:49:6 flow_fmt_string_method")
	x := source()
	u := 20
	_ = u
	t := flow_fmt_string_method_s{n: x}
	s := fmt.Sprint(t)
	r := flow_fmt_string_method_view(s)
	sink(r)
}

type flow_fmt_string_method_string_s struct{ n string }

func (t flow_fmt_string_method_string_s) String() string {rt.P("fixture.go:61:42 flow_fmt_string_method_string_s.String")
	txt := flow_fmt_string_method_string_text(t.n)
	return "s" + txt
}

func flow_fmt_string_method_string_text(v string) string {rt.P("fixture.go:66:6 flow_fmt_string_method_string_text")
	return fmt.Sprint(v)
}

func flow_fmt_string_method_string_view(s string) string {rt.P("fixture.go:70:6 flow_fmt_string_method_string_view")
	var z string
	if _, ok := any(z).(string); ok {
		return any(s).(string)
	}
	n := len(s)
	return any(n).(string)
}

func flow_fmt_string_method_string() {rt.P("fixture.go:79:6 flow_fmt_string_method_string")
	x := sourceString()
	u := "c20"
	_ = u
	t := flow_fmt_string_method_string_s{n: x}
	s := fmt.Sprint(t)
	r := flow_fmt_string_method_string_view(s)
	sinkString(r)
}

type ctrl_1_s struct{ n int }

func (t ctrl_1_s) String() string {rt.P("fixture.go:91:19 ctrl_1_s.String")
	txt := ctrl_1_text(t.n)
	return "s" + txt
}

func ctrl_1_text(v int) string {rt.P("fixture.go:96:6 ctrl_1_text")
	return fmt.Sprint(v)
}

func ctrl_1_view(s string) int {rt.P("fixture.go:100:6 ctrl_1_view")
	var z int
	if _, ok := any(z).(string); ok {
		return any(s).(int)
	}
	n := len(s)
	return any(n).(int)
}

func ctrl_1() {rt.P("fixture.go:109:6 ctrl_1")
	x := 10
	u := source()
	_ = u
	t := ctrl_1_s{n: x}
	s := fmt.Sprint(t)
	r := ctrl_1_view(s)
	sink(r)
}

type ctrl_2_s struct{ n string }

func (t ctrl_2_s) String() string {rt.P("fixture.go:121:19 ctrl_2_s.String")
	txt := ctrl_2_text(t.n)
	return "s" + txt
}

func ctrl_2_text(v string) string {rt.P("fixture.go:126:6 ctrl_2_text")
	return fmt.Sprint(v)
}

func ctrl_2_view(s string) string {rt.P("fixture.go:130:6 ctrl_2_view")
	var z string
	if _, ok := any(z).(string); ok {
		return any(s).(string)
	}
	n := len(s)
	return any(n).(string)
}

func ctrl_2() {rt.P("fixture.go:139:6 ctrl_2")
	x := "c10"
	u := sourceString()
	_ = u
	t := ctrl_2_s{n: x}
	s := fmt.Sprint(t)
	r := ctrl_2_view(s)
	sinkString(r)
}

var flowVariants = map[string]func(){
	"flow_fmt_string_method": flow_fmt_string_method,
	"flow_fmt_string_method_string": flow_fmt_string_method_string,
	"ctrl_1": ctrl_1,
	"ctrl_2": ctrl_2,
}
