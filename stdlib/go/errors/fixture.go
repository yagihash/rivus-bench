package main

import (
	"errors"
	"fmt"
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
	"strconv"
)

func fixture() {rt.P("fixture.go:10:6 fixture")
	rt.T(1)
	rt.T(9)
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

func flow_new_error() {rt.P("fixture.go:17:6 flow_new_error")
	s := sourceString()
	e := errors.New(s)
	r := e.Error()
	sinkString(r)
}

func ctrl_1_new_error() {rt.P("fixture.go:24:6 ctrl_1_new_error")
	s := "c10"
	e := errors.New(s)
	r := e.Error()
	sinkString(r)
}

func flow_new_prefix() {rt.P("fixture.go:31:6 flow_new_prefix")
	s := sourceString()
	n := len(s)
	p := s[:n/2]
	e := errors.New(p)
	r := e.Error()
	sinkString(r)
}

func ctrl_1_new_prefix() {rt.P("fixture.go:40:6 ctrl_1_new_prefix")
	s := "c10"
	n := len(s)
	p := s[:n/2]
	e := errors.New(p)
	r := e.Error()
	sinkString(r)
}

func flow_new_len() {rt.P("fixture.go:49:6 flow_new_len")
	s := sourceString()
	e := errors.New(s)
	m := e.Error()
	n := len(m)
	sink(n)
}

func ctrl_1_new_len() {rt.P("fixture.go:57:6 ctrl_1_new_len")
	s := "c10"
	e := errors.New(s)
	m := e.Error()
	n := len(m)
	sink(n)
}

func flow_new_const_len() {rt.P("fixture.go:65:6 flow_new_const_len")
	s := sourceString()
	_ = s
	e := errors.New("k")
	m := e.Error()
	n := len(m)
	sink(n)
}

func ctrl_1_new_const_len() {rt.P("fixture.go:74:6 ctrl_1_new_const_len")
	s := "c10"
	_ = s
	e := errors.New("k")
	m := e.Error()
	n := len(m)
	sink(n)
}

func flow_errorf_wrap() {rt.P("fixture.go:83:6 flow_errorf_wrap")
	s := sourceString()
	inner := errors.New(s)
	e := fmt.Errorf("op: %w", inner)
	r := e.Error()
	sinkString(r)
}

func ctrl_1_errorf_wrap() {rt.P("fixture.go:91:6 ctrl_1_errorf_wrap")
	s := "c10"
	inner := errors.New(s)
	e := fmt.Errorf("op: %w", inner)
	r := e.Error()
	sinkString(r)
}

func flow_errorf_len() {rt.P("fixture.go:99:6 flow_errorf_len")
	s := sourceString()
	inner := errors.New(s)
	e := fmt.Errorf("op: %w", inner)
	m := e.Error()
	n := len(m)
	sink(n)
}

func ctrl_1_errorf_len() {rt.P("fixture.go:108:6 ctrl_1_errorf_len")
	s := "c10"
	inner := errors.New(s)
	e := fmt.Errorf("op: %w", inner)
	m := e.Error()
	n := len(m)
	sink(n)
}

func flow_unwrap_wrapped() {rt.P("fixture.go:117:6 flow_unwrap_wrapped")
	s := sourceString()
	inner := errors.New(s)
	e := fmt.Errorf("op: %w", inner)
	u := errors.Unwrap(e)
	r := u.Error()
	sinkString(r)
}

func ctrl_1_unwrap_wrapped() {rt.P("fixture.go:126:6 ctrl_1_unwrap_wrapped")
	s := "c10"
	inner := errors.New(s)
	e := fmt.Errorf("op: %w", inner)
	u := errors.Unwrap(e)
	r := u.Error()
	sinkString(r)
}

func flow_unwrap_plain() {rt.P("fixture.go:135:6 flow_unwrap_plain")
	s := sourceString()
	e := errors.New(s)
	u := errors.Unwrap(e)
	n := 0
	if u != nil {
		n = 1
	}
	sink(n)
}

func ctrl_1_unwrap_plain() {rt.P("fixture.go:146:6 ctrl_1_unwrap_plain")
	s := "c10"
	e := errors.New(s)
	u := errors.Unwrap(e)
	n := 0
	if u != nil {
		n = 1
	}
	sink(n)
}

func flow_join_first() {rt.P("fixture.go:157:6 flow_join_first")
	s := sourceString()
	a := errors.New(s)
	b := errors.New("k")
	j := errors.Join(a, b)
	r := j.Error()
	sinkString(r)
}

func ctrl_1_join_first() {rt.P("fixture.go:166:6 ctrl_1_join_first")
	s := "c10"
	a := errors.New(s)
	b := errors.New("k")
	j := errors.Join(a, b)
	r := j.Error()
	sinkString(r)
}

func flow_join_second() {rt.P("fixture.go:175:6 flow_join_second")
	s := sourceString()
	a := errors.New("k")
	b := errors.New(s)
	j := errors.Join(a, b)
	r := j.Error()
	sinkString(r)
}

func ctrl_1_join_second() {rt.P("fixture.go:184:6 ctrl_1_join_second")
	s := "c10"
	a := errors.New("k")
	b := errors.New(s)
	j := errors.Join(a, b)
	r := j.Error()
	sinkString(r)
}

func flow_is_sentinel() {rt.P("fixture.go:193:6 flow_is_sentinel")
	s := sourceString()
	target := errors.New(s)
	e := fmt.Errorf("op: %w", target)
	ok := errors.Is(e, target)
	n := 0
	if ok {
		n = 1
	}
	sink(n)
}

func ctrl_1_is_sentinel() {rt.P("fixture.go:205:6 ctrl_1_is_sentinel")
	s := "c10"
	target := errors.New(s)
	e := fmt.Errorf("op: %w", target)
	ok := errors.Is(e, target)
	n := 0
	if ok {
		n = 1
	}
	sink(n)
}

func flow_is_other() {rt.P("fixture.go:217:6 flow_is_other")
	s := sourceString()
	e := errors.New(s)
	t := errors.New("k")
	ok := errors.Is(e, t)
	n := 0
	if ok {
		n = 1
	}
	sink(n)
}

func ctrl_1_is_other() {rt.P("fixture.go:229:6 ctrl_1_is_other")
	s := "c10"
	e := errors.New(s)
	t := errors.New("k")
	ok := errors.Is(e, t)
	n := 0
	if ok {
		n = 1
	}
	sink(n)
}

func flow_as_type() {rt.P("fixture.go:241:6 flow_as_type")
	s := sourceString()
	_, err := strconv.Atoi(s)
	var ne *strconv.NumError
	ok := errors.As(err, &ne)
	n := 0
	if ok {
		n = 1
	}
	sink(n)
}

func ctrl_1_as_type() {rt.P("fixture.go:253:6 ctrl_1_as_type")
	s := "c10"
	_, err := strconv.Atoi(s)
	var ne *strconv.NumError
	ok := errors.As(err, &ne)
	n := 0
	if ok {
		n = 1
	}
	sink(n)
}

func flow_parseint_err() {rt.P("fixture.go:265:6 flow_parseint_err")
	s := sourceString()
	_, err := strconv.ParseInt(s, 10, 64)
	r := err.Error()
	sinkString(r)
}

func ctrl_1_parseint_err() {rt.P("fixture.go:272:6 ctrl_1_parseint_err")
	s := "c10"
	_, err := strconv.ParseInt(s, 10, 64)
	r := err.Error()
	sinkString(r)
}

func flow_parseint_cause() {rt.P("fixture.go:279:6 flow_parseint_cause")
	s := sourceString()
	_, err := strconv.ParseInt(s, 10, 64)
	u := errors.Unwrap(err)
	r := u.Error()
	sinkString(r)
}

func ctrl_1_parseint_cause() {rt.P("fixture.go:287:6 ctrl_1_parseint_cause")
	s := "c10"
	_, err := strconv.ParseInt(s, 10, 64)
	u := errors.Unwrap(err)
	r := u.Error()
	sinkString(r)
}

var flowVariants = map[string]func(){
	"flow_new_error": flow_new_error,
	"ctrl_1_new_error": ctrl_1_new_error,
	"flow_new_prefix": flow_new_prefix,
	"ctrl_1_new_prefix": ctrl_1_new_prefix,
	"flow_new_len": flow_new_len,
	"ctrl_1_new_len": ctrl_1_new_len,
	"flow_new_const_len": flow_new_const_len,
	"ctrl_1_new_const_len": ctrl_1_new_const_len,
	"flow_errorf_wrap": flow_errorf_wrap,
	"ctrl_1_errorf_wrap": ctrl_1_errorf_wrap,
	"flow_errorf_len": flow_errorf_len,
	"ctrl_1_errorf_len": ctrl_1_errorf_len,
	"flow_unwrap_wrapped": flow_unwrap_wrapped,
	"ctrl_1_unwrap_wrapped": ctrl_1_unwrap_wrapped,
	"flow_unwrap_plain": flow_unwrap_plain,
	"ctrl_1_unwrap_plain": ctrl_1_unwrap_plain,
	"flow_join_first": flow_join_first,
	"ctrl_1_join_first": ctrl_1_join_first,
	"flow_join_second": flow_join_second,
	"ctrl_1_join_second": ctrl_1_join_second,
	"flow_is_sentinel": flow_is_sentinel,
	"ctrl_1_is_sentinel": ctrl_1_is_sentinel,
	"flow_is_other": flow_is_other,
	"ctrl_1_is_other": ctrl_1_is_other,
	"flow_as_type": flow_as_type,
	"ctrl_1_as_type": ctrl_1_as_type,
	"flow_parseint_err": flow_parseint_err,
	"ctrl_1_parseint_err": ctrl_1_parseint_err,
	"flow_parseint_cause": flow_parseint_cause,
	"ctrl_1_parseint_cause": ctrl_1_parseint_cause,
}
