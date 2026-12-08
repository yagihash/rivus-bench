package main

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func ctxFileE(ctxSrc int) {rt.P("carrier.go:7:6 ctxFileE")
	s := []int{ctxSrc, 20}
	c := 30
	r := 0
	for i, v := range s {
		if i == 0 {
			s[1] = c
		}
		r += v
	}
	sink(r)
}

func ctxFileC(ctxSrc int) {rt.P("carrier.go:20:6 ctxFileC")
	s := []int{10, ctxSrc}
	c := 30
	r := 0
	for i, v := range s {
		if i == 0 {
			s[1] = c
		}
		r += v
	}
	sink(r)
}

func ctxFileSE(ctxSrc string) {rt.P("carrier.go:33:6 ctxFileSE")
	s := []string{ctxSrc, "c20"}
	c := "c30"
	r := ""
	for i, v := range s {
		if i == 0 {
			s[1] = c
		}
		r += v
	}
	sinkString(r)
}

func ctxFileSC(ctxSrc string) {rt.P("carrier.go:46:6 ctxFileSC")
	s := []string{"c10", ctxSrc}
	c := "c30"
	r := ""
	for i, v := range s {
		if i == 0 {
			s[1] = c
		}
		r += v
	}
	sinkString(r)
}
