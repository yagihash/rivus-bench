package main

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func ctxFileE(ctxSrc int) {rt.P("carrier.go:7:6 ctxFileE")
	x := ctxSrc
	u := 20
	_ = u
	s := flowText(x)
	n := len(s)
	b := s[n-1]
	r := int(b)
	sink(r)
}

func ctxFileC(ctxSrc int) {rt.P("carrier.go:18:6 ctxFileC")
	x := 10
	u := ctxSrc
	_ = u
	s := flowText(x)
	n := len(s)
	b := s[n-1]
	r := int(b)
	sink(r)
}

func ctxFileSE(ctxSrc string) {rt.P("carrier.go:29:6 ctxFileSE")
	x := ctxSrc
	u := "c20"
	_ = u
	s := flowText(x)
	n := len(s)
	b := s[n-1]
	r := string(b)
	sinkString(r)
}

func ctxFileSC(ctxSrc string) {rt.P("carrier.go:40:6 ctxFileSC")
	x := "c10"
	u := ctxSrc
	_ = u
	s := flowText(x)
	n := len(s)
	b := s[n-1]
	r := string(b)
	sinkString(r)
}
