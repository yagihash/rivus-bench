package main

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func ctxFileE(ctxSrc int) {rt.P("carrier.go:7:6 ctxFileE")
	a := ctxSrc
	b := 20
	c := 50
	u := 30
	_ = u
	s := append([]int{}, a)
	t := make([]int, 1)
	copy(t, s)
	hi := max(t[0], b)
	top := flowHiflow_builtin_append__file()
	lo := min(top, c)
	sink(hi + lo)
}

func ctxFileC(ctxSrc int) {rt.P("carrier.go:22:6 ctxFileC")
	a := 10
	b := 20
	c := 50
	u := ctxSrc
	_ = u
	s := append([]int{}, a)
	t := make([]int, 1)
	copy(t, s)
	hi := max(t[0], b)
	top := flowHictrl_1__file()
	lo := min(top, c)
	sink(hi + lo)
}

func ctxFileSE(ctxSrc string) {rt.P("carrier.go:37:6 ctxFileSE")
	a := ctxSrc
	b := "c20"
	c := "c50"
	u := "c30"
	_ = u
	s := append([]string{}, a)
	t := make([]string, 1)
	copy(t, s)
	hi := max(t[0], b)
	top := flowHiflow_builtin_append_string__file()
	lo := min(top, c)
	sinkString(hi + lo)
}

func ctxFileSC(ctxSrc string) {rt.P("carrier.go:52:6 ctxFileSC")
	a := "c10"
	b := "c20"
	c := "c50"
	u := ctxSrc
	_ = u
	s := append([]string{}, a)
	t := make([]string, 1)
	copy(t, s)
	hi := max(t[0], b)
	top := flowHictrl_2__file()
	lo := min(top, c)
	sinkString(hi + lo)
}
