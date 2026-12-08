package main

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func ctxFileE(ctxSrc int) {rt.P("carrier.go:7:6 ctxFileE")
	a := [2]int{ctxSrc, 20}
	c := 30
	p := &a
	r := 0
	for i, v := range p {
		if i == 0 {
			a[1] = c
		}
		r += v
	}
	sink(r)
}

func ctxFileC(ctxSrc int) {rt.P("carrier.go:21:6 ctxFileC")
	a := [2]int{10, ctxSrc}
	c := 30
	p := &a
	r := 0
	for i, v := range p {
		if i == 0 {
			a[1] = c
		}
		r += v
	}
	sink(r)
}

func ctxFileSE(ctxSrc string) {rt.P("carrier.go:35:6 ctxFileSE")
	a := [2]string{ctxSrc, "c20"}
	c := "c30"
	p := &a
	r := ""
	for i, v := range p {
		if i == 0 {
			a[1] = c
		}
		r += v
	}
	sinkString(r)
}

func ctxFileSC(ctxSrc string) {rt.P("carrier.go:49:6 ctxFileSC")
	a := [2]string{"c10", ctxSrc}
	c := "c30"
	p := &a
	r := ""
	for i, v := range p {
		if i == 0 {
			a[1] = c
		}
		r += v
	}
	sinkString(r)
}
