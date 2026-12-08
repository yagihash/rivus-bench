package main

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func ctxFileE(ctxSrc int) {rt.P("carrier.go:7:6 ctxFileE")
	t := 30 & 1
	u := 40
	_ = u
	if rt.D() {
		t = 1
	}
	r := 0
	switch t {
	case 0:
		r = ctxSrc
	case 1:
		r = 20
	}
	sink(r)
}

func ctxFileI(ctxSrc int) {rt.P("carrier.go:24:6 ctxFileI")
	t := ctxSrc & 1
	u := 40
	_ = u
	if rt.D() {
		t = 1
	}
	r := 0
	switch t {
	case 0:
		r = 10
	case 1:
		r = 20
	}
	sink(r)
}

func ctxFileC(ctxSrc int) {rt.P("carrier.go:41:6 ctxFileC")
	t := 30 & 1
	u := ctxSrc
	_ = u
	if rt.D() {
		t = 1
	}
	r := 0
	switch t {
	case 0:
		r = 10
	case 1:
		r = 20
	}
	sink(r)
}

func ctxFileSE(ctxSrc string) {rt.P("carrier.go:58:6 ctxFileSE")
	t := 30 & 1
	u := "c40"
	_ = u
	if rt.D() {
		t = 1
	}
	r := ""
	switch t {
	case 0:
		r = ctxSrc
	case 1:
		r = "c20"
	}
	sinkString(r)
}

func ctxFileSC(ctxSrc string) {rt.P("carrier.go:75:6 ctxFileSC")
	t := 30 & 1
	u := ctxSrc
	_ = u
	if rt.D() {
		t = 1
	}
	r := ""
	switch t {
	case 0:
		r = "c10"
	case 1:
		r = "c20"
	}
	sinkString(r)
}
