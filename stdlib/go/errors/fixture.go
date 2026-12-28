package main

import (
	"errors"
	"fmt"
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
	"net/http"
	"strconv"
)

func fixture() {rt.P("fixture.go:11:6 fixture")
	rt.T(1)
	rt.T(9)
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

func flow_new_error() {rt.P("fixture.go:18:6 flow_new_error")
	s := sourceString()
	e := errors.New(s)
	r := e.Error()
	sinkString(r)
}

func ctrl_1_new_error() {rt.P("fixture.go:25:6 ctrl_1_new_error")
	s := "c10"
	e := errors.New(s)
	r := e.Error()
	sinkString(r)
}

func flow_new_prefix() {rt.P("fixture.go:32:6 flow_new_prefix")
	s := sourceString()
	n := len(s)
	p := s[:n/2]
	e := errors.New(p)
	r := e.Error()
	sinkString(r)
}

func ctrl_1_new_prefix() {rt.P("fixture.go:41:6 ctrl_1_new_prefix")
	s := "c10"
	n := len(s)
	p := s[:n/2]
	e := errors.New(p)
	r := e.Error()
	sinkString(r)
}

func flow_new_len() {rt.P("fixture.go:50:6 flow_new_len")
	s := sourceString()
	e := errors.New(s)
	m := e.Error()
	n := len(m)
	sink(n)
}

func ctrl_1_new_len() {rt.P("fixture.go:58:6 ctrl_1_new_len")
	s := "c10"
	e := errors.New(s)
	m := e.Error()
	n := len(m)
	sink(n)
}

func flow_new_const_len() {rt.P("fixture.go:66:6 flow_new_const_len")
	s := sourceString()
	_ = s
	e := errors.New("k")
	m := e.Error()
	n := len(m)
	sink(n)
}

func ctrl_1_new_const_len() {rt.P("fixture.go:75:6 ctrl_1_new_const_len")
	s := "c10"
	_ = s
	e := errors.New("k")
	m := e.Error()
	n := len(m)
	sink(n)
}

func flow_errorf_wrap() {rt.P("fixture.go:84:6 flow_errorf_wrap")
	s := sourceString()
	inner := errors.New(s)
	e := fmt.Errorf("op: %w", inner)
	r := e.Error()
	sinkString(r)
}

func ctrl_1_errorf_wrap() {rt.P("fixture.go:92:6 ctrl_1_errorf_wrap")
	s := "c10"
	inner := errors.New(s)
	e := fmt.Errorf("op: %w", inner)
	r := e.Error()
	sinkString(r)
}

func flow_errorf_len() {rt.P("fixture.go:100:6 flow_errorf_len")
	s := sourceString()
	inner := errors.New(s)
	e := fmt.Errorf("op: %w", inner)
	m := e.Error()
	n := len(m)
	sink(n)
}

func ctrl_1_errorf_len() {rt.P("fixture.go:109:6 ctrl_1_errorf_len")
	s := "c10"
	inner := errors.New(s)
	e := fmt.Errorf("op: %w", inner)
	m := e.Error()
	n := len(m)
	sink(n)
}

func flow_unwrap_wrapped() {rt.P("fixture.go:118:6 flow_unwrap_wrapped")
	s := sourceString()
	inner := errors.New(s)
	e := fmt.Errorf("op: %w", inner)
	u := errors.Unwrap(e)
	r := u.Error()
	sinkString(r)
}

func ctrl_1_unwrap_wrapped() {rt.P("fixture.go:127:6 ctrl_1_unwrap_wrapped")
	s := "c10"
	inner := errors.New(s)
	e := fmt.Errorf("op: %w", inner)
	u := errors.Unwrap(e)
	r := u.Error()
	sinkString(r)
}

func flow_unwrap_plain() {rt.P("fixture.go:136:6 flow_unwrap_plain")
	s := sourceString()
	e := errors.New(s)
	u := errors.Unwrap(e)
	n := 0
	if u != nil {
		n = 1
	}
	sink(n)
}

func ctrl_1_unwrap_plain() {rt.P("fixture.go:147:6 ctrl_1_unwrap_plain")
	s := "c10"
	e := errors.New(s)
	u := errors.Unwrap(e)
	n := 0
	if u != nil {
		n = 1
	}
	sink(n)
}

func flow_join_first() {rt.P("fixture.go:158:6 flow_join_first")
	s := sourceString()
	a := errors.New(s)
	b := errors.New("k")
	j := errors.Join(a, b)
	r := j.Error()
	sinkString(r)
}

func ctrl_1_join_first() {rt.P("fixture.go:167:6 ctrl_1_join_first")
	s := "c10"
	a := errors.New(s)
	b := errors.New("k")
	j := errors.Join(a, b)
	r := j.Error()
	sinkString(r)
}

func flow_join_second() {rt.P("fixture.go:176:6 flow_join_second")
	s := sourceString()
	a := errors.New("k")
	b := errors.New(s)
	j := errors.Join(a, b)
	r := j.Error()
	sinkString(r)
}

func ctrl_1_join_second() {rt.P("fixture.go:185:6 ctrl_1_join_second")
	s := "c10"
	a := errors.New("k")
	b := errors.New(s)
	j := errors.Join(a, b)
	r := j.Error()
	sinkString(r)
}

func flow_is_sentinel() {rt.P("fixture.go:194:6 flow_is_sentinel")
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

func ctrl_1_is_sentinel() {rt.P("fixture.go:206:6 ctrl_1_is_sentinel")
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

func flow_is_other() {rt.P("fixture.go:218:6 flow_is_other")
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

func ctrl_1_is_other() {rt.P("fixture.go:230:6 ctrl_1_is_other")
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

func flow_as_type() {rt.P("fixture.go:242:6 flow_as_type")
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

func ctrl_1_as_type() {rt.P("fixture.go:254:6 ctrl_1_as_type")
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

func flow_parseint_err() {rt.P("fixture.go:266:6 flow_parseint_err")
	s := sourceString()
	_, err := strconv.ParseInt(s, 10, 64)
	r := err.Error()
	sinkString(r)
}

func ctrl_1_parseint_err() {rt.P("fixture.go:273:6 ctrl_1_parseint_err")
	s := "c10"
	_, err := strconv.ParseInt(s, 10, 64)
	r := err.Error()
	sinkString(r)
}

func flow_parseint_cause() {rt.P("fixture.go:280:6 flow_parseint_cause")
	s := sourceString()
	_, err := strconv.ParseInt(s, 10, 64)
	u := errors.Unwrap(err)
	r := u.Error()
	sinkString(r)
}

func ctrl_1_parseint_cause() {rt.P("fixture.go:288:6 ctrl_1_parseint_cause")
	s := "c10"
	_, err := strconv.ParseInt(s, 10, 64)
	u := errors.Unwrap(err)
	r := u.Error()
	sinkString(r)
}

func flow_client_get_url() {rt.P("fixture.go:296:6 flow_client_get_url")
	s := sourceString()
	_, err := (&http.Client{}).Get("x://h/" + s)
	r := err.Error()
	sinkString(r)
}

func ctrl_1_client_get_url() {rt.P("fixture.go:303:6 ctrl_1_client_get_url")
	s := "c10"
	_, err := (&http.Client{}).Get("x://h/" + s)
	r := err.Error()
	sinkString(r)
}

func flow_client_get_cause() {rt.P("fixture.go:310:6 flow_client_get_cause")
	s := sourceString()
	_, err := (&http.Client{}).Get("x://h/" + s)
	u := errors.Unwrap(err)
	r := u.Error()
	sinkString(r)
}

func ctrl_1_client_get_cause() {rt.P("fixture.go:318:6 ctrl_1_client_get_cause")
	s := "c10"
	_, err := (&http.Client{}).Get("x://h/" + s)
	u := errors.Unwrap(err)
	r := u.Error()
	sinkString(r)
}

func flow_client_do_url() {rt.P("fixture.go:326:6 flow_client_do_url")
	s := sourceString()
	req, err := http.NewRequest(http.MethodGet, "x://h/"+s, nil)
	if err != nil {
		panic(err)
	}
	_, err = (&http.Client{}).Do(req)
	r := err.Error()
	sinkString(r)
}

func ctrl_1_client_do_url() {rt.P("fixture.go:337:6 ctrl_1_client_do_url")
	s := "c10"
	req, err := http.NewRequest(http.MethodGet, "x://h/"+s, nil)
	if err != nil {
		panic(err)
	}
	_, err = (&http.Client{}).Do(req)
	r := err.Error()
	sinkString(r)
}

func flow_client_do_cause() {rt.P("fixture.go:348:6 flow_client_do_cause")
	s := sourceString()
	req, err := http.NewRequest(http.MethodGet, "x://h/"+s, nil)
	if err != nil {
		panic(err)
	}
	_, err = (&http.Client{}).Do(req)
	u := errors.Unwrap(err)
	r := u.Error()
	sinkString(r)
}

func ctrl_1_client_do_cause() {rt.P("fixture.go:360:6 ctrl_1_client_do_cause")
	s := "c10"
	req, err := http.NewRequest(http.MethodGet, "x://h/"+s, nil)
	if err != nil {
		panic(err)
	}
	_, err = (&http.Client{}).Do(req)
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
	"flow_client_get_url": flow_client_get_url,
	"ctrl_1_client_get_url": ctrl_1_client_get_url,
	"flow_client_get_cause": flow_client_get_cause,
	"ctrl_1_client_get_cause": ctrl_1_client_get_cause,
	"flow_client_do_url": flow_client_do_url,
	"ctrl_1_client_do_url": ctrl_1_client_do_url,
	"flow_client_do_cause": flow_client_do_cause,
	"ctrl_1_client_do_cause": ctrl_1_client_do_cause,
}
