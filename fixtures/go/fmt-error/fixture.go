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
