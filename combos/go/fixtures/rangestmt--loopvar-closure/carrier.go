package main

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func ctxFileE(ctxSrc int) {rt.P("carrier.go:7:6 ctxFileE")
	s := []int{ctxSrc, 20}
	var fs []func() int
	for _, v := range s {
		fs = append(fs, func() int {rt.P("carrier.go:11:19 func-lit")
			return v
		})
	}
	r := fs[0]()
	sink(r)
}

func ctxFileC(ctxSrc int) {rt.P("carrier.go:19:6 ctxFileC")
	s := []int{10, ctxSrc}
	var fs []func() int
	for _, v := range s {
		fs = append(fs, func() int {rt.P("carrier.go:23:19 func-lit")
			return v
		})
	}
	r := fs[0]()
	sink(r)
}

func ctxFileSE(ctxSrc string) {rt.P("carrier.go:31:6 ctxFileSE")
	s := []string{ctxSrc, "c20"}
	var fs []func() string
	for _, v := range s {
		fs = append(fs, func() string {rt.P("carrier.go:35:19 func-lit")
			return v
		})
	}
	r := fs[0]()
	sinkString(r)
}

func ctxFileSC(ctxSrc string) {rt.P("carrier.go:43:6 ctxFileSC")
	s := []string{"c10", ctxSrc}
	var fs []func() string
	for _, v := range s {
		fs = append(fs, func() string {rt.P("carrier.go:47:19 func-lit")
			return v
		})
	}
	r := fs[0]()
	sinkString(r)
}
