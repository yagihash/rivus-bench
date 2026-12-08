package main

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func ctxFileE(ctxSrc int) {rt.P("carrier.go:7:6 ctxFileE")
	s := []int{10, ctxSrc}
	t := s[0:1:1]
	c := 30
	t = append(t, c)
	_ = t
	r := s[1]
	sink(r)
}

func ctxFileC(ctxSrc int) {rt.P("carrier.go:17:6 ctxFileC")
	s := []int{10, 20}
	t := s[0:1:1]
	c := ctxSrc
	t = append(t, c)
	_ = t
	r := s[1]
	sink(r)
}

func ctxFileSE(ctxSrc string) {rt.P("carrier.go:27:6 ctxFileSE")
	s := []string{"c10", ctxSrc}
	t := s[0:1:1]
	c := "c30"
	t = append(t, c)
	_ = t
	r := s[1]
	sinkString(r)
}

func ctxFileSC(ctxSrc string) {rt.P("carrier.go:37:6 ctxFileSC")
	s := []string{"c10", "c20"}
	t := s[0:1:1]
	c := ctxSrc
	t = append(t, c)
	_ = t
	r := s[1]
	sinkString(r)
}
