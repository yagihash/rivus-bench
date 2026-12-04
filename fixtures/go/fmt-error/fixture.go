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

type flowE struct{ n int }

func (t flowE) Error() string {rt.P("fixture.go:47:16 flowE.Error")
	b := make([]byte, t.n&7)
	return string(b)
}

func flow_fmt_error_method() {rt.P("fixture.go:52:6 flow_fmt_error_method")
	x := source()
	u := 20
	_ = u
	t := flowE{n: x}
	s := fmt.Sprint(t)
	r := len(s)
	sink(r)
}

func ctrl_1() {rt.P("fixture.go:62:6 ctrl_1")
	x := 10
	u := source()
	_ = u
	t := flowE{n: x}
	s := fmt.Sprint(t)
	r := len(s)
	sink(r)
}

var flowVariants = map[string]func(){
	"flow_fmt_error_method": flow_fmt_error_method,
	"ctrl_1": ctrl_1,
}
