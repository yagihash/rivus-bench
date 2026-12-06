package main

import (
	"errors"
	"fmt"
	"os"

	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

type E struct{ code int }

func (e E) Error() string {rt.P("fixture.go:13:12 E.Error")
	rt.T(10)
	if rt.D() {
		rt.T(11)
		return "e1"
	}
	rt.T(12)
	return "e"
}

func fixture() {rt.P("fixture.go:23:6 fixture")
	rt.T(1)
	e := E{1}
	var err error = e
	a := fmt.Sprint(e)
	b := fmt.Sprintf("%v", err)
	c := fmt.Sprintf("%s", err)
	// %w formats the wrapped error with Error(); u.Error() below is a written call.
	w := fmt.Errorf("wrap: %w", e)
	u := errors.Unwrap(w)
	d := u.Error()
	// Println writes to stdout, which carries the driver's output: point it at /dev/null.
	stdout := os.Stdout
	os.Stdout, _ = os.OpenFile(os.DevNull, os.O_WRONLY, 0)
	fmt.Println(e)
	os.Stdout = stdout
	rt.T(2)
	_, _, _, _ = a, b, c, d
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

type flow_fmt_error_method_e struct{ n int }

func (t flow_fmt_error_method_e) Error() string {rt.P("fixture.go:47:34 flow_fmt_error_method_e.Error")
	txt := flow_fmt_error_method_text(t.n)
	return "e" + txt
}

func flow_fmt_error_method_text(v int) string {rt.P("fixture.go:52:6 flow_fmt_error_method_text")
	return fmt.Sprint(v)
}

func flow_fmt_error_method_view(s string) int {rt.P("fixture.go:56:6 flow_fmt_error_method_view")
	var z int
	if _, ok := any(z).(string); ok {
		return any(s).(int)
	}
	n := len(s)
	return any(n).(int)
}

func flow_fmt_error_method() {rt.P("fixture.go:65:6 flow_fmt_error_method")
	x := source()
	u := 20
	_ = u
	t := flow_fmt_error_method_e{n: x}
	s := fmt.Sprint(t)
	r := flow_fmt_error_method_view(s)
	sink(r)
}

type flow_fmt_error_method_string_e struct{ n string }

func (t flow_fmt_error_method_string_e) Error() string {rt.P("fixture.go:77:41 flow_fmt_error_method_string_e.Error")
	txt := flow_fmt_error_method_string_text(t.n)
	return "e" + txt
}

func flow_fmt_error_method_string_text(v string) string {rt.P("fixture.go:82:6 flow_fmt_error_method_string_text")
	return fmt.Sprint(v)
}

func flow_fmt_error_method_string_view(s string) string {rt.P("fixture.go:86:6 flow_fmt_error_method_string_view")
	var z string
	if _, ok := any(z).(string); ok {
		return any(s).(string)
	}
	n := len(s)
	return any(n).(string)
}

func flow_fmt_error_method_string() {rt.P("fixture.go:95:6 flow_fmt_error_method_string")
	x := sourceString()
	u := "c20"
	_ = u
	t := flow_fmt_error_method_string_e{n: x}
	s := fmt.Sprint(t)
	r := flow_fmt_error_method_string_view(s)
	sinkString(r)
}

type ctrl_1_e struct{ n int }

func (t ctrl_1_e) Error() string {rt.P("fixture.go:107:19 ctrl_1_e.Error")
	txt := ctrl_1_text(t.n)
	return "e" + txt
}

func ctrl_1_text(v int) string {rt.P("fixture.go:112:6 ctrl_1_text")
	return fmt.Sprint(v)
}

func ctrl_1_view(s string) int {rt.P("fixture.go:116:6 ctrl_1_view")
	var z int
	if _, ok := any(z).(string); ok {
		return any(s).(int)
	}
	n := len(s)
	return any(n).(int)
}

func ctrl_1() {rt.P("fixture.go:125:6 ctrl_1")
	x := 10
	u := source()
	_ = u
	t := ctrl_1_e{n: x}
	s := fmt.Sprint(t)
	r := ctrl_1_view(s)
	sink(r)
}

type ctrl_2_e struct{ n string }

func (t ctrl_2_e) Error() string {rt.P("fixture.go:137:19 ctrl_2_e.Error")
	txt := ctrl_2_text(t.n)
	return "e" + txt
}

func ctrl_2_text(v string) string {rt.P("fixture.go:142:6 ctrl_2_text")
	return fmt.Sprint(v)
}

func ctrl_2_view(s string) string {rt.P("fixture.go:146:6 ctrl_2_view")
	var z string
	if _, ok := any(z).(string); ok {
		return any(s).(string)
	}
	n := len(s)
	return any(n).(string)
}

func ctrl_2() {rt.P("fixture.go:155:6 ctrl_2")
	x := "c10"
	u := sourceString()
	_ = u
	t := ctrl_2_e{n: x}
	s := fmt.Sprint(t)
	r := ctrl_2_view(s)
	sinkString(r)
}

var flowVariants = map[string]func(){
	"flow_fmt_error_method": flow_fmt_error_method,
	"flow_fmt_error_method_string": flow_fmt_error_method_string,
	"ctrl_1": ctrl_1,
	"ctrl_2": ctrl_2,
}
