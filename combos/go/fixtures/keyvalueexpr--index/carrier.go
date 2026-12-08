package main

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func ctxFileE(ctxSrc int) {rt.P("carrier.go:7:6 ctxFileE")
	s := []int{2: ctxSrc, 0: 20}
	r := s[2]
	sink(r)
}

func ctxFileC(ctxSrc int) {rt.P("carrier.go:13:6 ctxFileC")
	s := []int{2: 10, 0: ctxSrc}
	r := s[2]
	sink(r)
}

func ctxFileSE(ctxSrc string) {rt.P("carrier.go:19:6 ctxFileSE")
	s := []string{2: ctxSrc, 0: "c20"}
	r := s[2]
	sinkString(r)
}

func ctxFileSC(ctxSrc string) {rt.P("carrier.go:25:6 ctxFileSC")
	s := []string{2: "c10", 0: ctxSrc}
	r := s[2]
	sinkString(r)
}
