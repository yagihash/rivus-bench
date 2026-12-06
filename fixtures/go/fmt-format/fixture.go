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

type flow_fmt_format_method_f struct{ n int }

func (t flow_fmt_format_method_f) Format(f fmt.State, verb rune) {rt.P("fixture.go:41:35 flow_fmt_format_method_f.Format")
	txt := flow_fmt_format_method_text(t.n)
	b := []byte(txt)
	f.Write(b)
}

func flow_fmt_format_method_text(v int) string {rt.P("fixture.go:47:6 flow_fmt_format_method_text")
	return fmt.Sprint(v)
}

func flow_fmt_format_method_view(s string) int {rt.P("fixture.go:51:6 flow_fmt_format_method_view")
	var z int
	if _, ok := any(z).(string); ok {
		return any(s).(int)
	}
	n := len(s)
	return any(n).(int)
}

func flow_fmt_format_method() {rt.P("fixture.go:60:6 flow_fmt_format_method")
	x := source()
	u := 20
	_ = u
	t := flow_fmt_format_method_f{n: x}
	s := fmt.Sprint(t)
	r := flow_fmt_format_method_view(s)
	sink(r)
}

type flow_fmt_format_method_string_f struct{ n string }

func (t flow_fmt_format_method_string_f) Format(f fmt.State, verb rune) {rt.P("fixture.go:72:42 flow_fmt_format_method_string_f.Format")
	txt := flow_fmt_format_method_string_text(t.n)
	b := []byte(txt)
	f.Write(b)
}

func flow_fmt_format_method_string_text(v string) string {rt.P("fixture.go:78:6 flow_fmt_format_method_string_text")
	return fmt.Sprint(v)
}

func flow_fmt_format_method_string_view(s string) string {rt.P("fixture.go:82:6 flow_fmt_format_method_string_view")
	var z string
	if _, ok := any(z).(string); ok {
		return any(s).(string)
	}
	n := len(s)
	return any(n).(string)
}

func flow_fmt_format_method_string() {rt.P("fixture.go:91:6 flow_fmt_format_method_string")
	x := sourceString()
	u := "c20"
	_ = u
	t := flow_fmt_format_method_string_f{n: x}
	s := fmt.Sprint(t)
	r := flow_fmt_format_method_string_view(s)
	sinkString(r)
}

type ctrl_1_f struct{ n int }

func (t ctrl_1_f) Format(f fmt.State, verb rune) {rt.P("fixture.go:103:19 ctrl_1_f.Format")
	txt := ctrl_1_text(t.n)
	b := []byte(txt)
	f.Write(b)
}

func ctrl_1_text(v int) string {rt.P("fixture.go:109:6 ctrl_1_text")
	return fmt.Sprint(v)
}

func ctrl_1_view(s string) int {rt.P("fixture.go:113:6 ctrl_1_view")
	var z int
	if _, ok := any(z).(string); ok {
		return any(s).(int)
	}
	n := len(s)
	return any(n).(int)
}

func ctrl_1() {rt.P("fixture.go:122:6 ctrl_1")
	x := 10
	u := source()
	_ = u
	t := ctrl_1_f{n: x}
	s := fmt.Sprint(t)
	r := ctrl_1_view(s)
	sink(r)
}

type ctrl_2_f struct{ n string }

func (t ctrl_2_f) Format(f fmt.State, verb rune) {rt.P("fixture.go:134:19 ctrl_2_f.Format")
	txt := ctrl_2_text(t.n)
	b := []byte(txt)
	f.Write(b)
}

func ctrl_2_text(v string) string {rt.P("fixture.go:140:6 ctrl_2_text")
	return fmt.Sprint(v)
}

func ctrl_2_view(s string) string {rt.P("fixture.go:144:6 ctrl_2_view")
	var z string
	if _, ok := any(z).(string); ok {
		return any(s).(string)
	}
	n := len(s)
	return any(n).(string)
}

func ctrl_2() {rt.P("fixture.go:153:6 ctrl_2")
	x := "c10"
	u := sourceString()
	_ = u
	t := ctrl_2_f{n: x}
	s := fmt.Sprint(t)
	r := ctrl_2_view(s)
	sinkString(r)
}

var flowVariants = map[string]func(){
	"flow_fmt_format_method": flow_fmt_format_method,
	"flow_fmt_format_method_string": flow_fmt_format_method_string,
	"ctrl_1": ctrl_1,
	"ctrl_2": ctrl_2,
}
