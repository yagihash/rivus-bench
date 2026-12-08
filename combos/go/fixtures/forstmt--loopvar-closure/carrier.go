package main

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func ctxFileE(ctxSrc int) {rt.P("carrier.go:7:6 ctxFileE")
	var fs []func() int
	for i, v := 0, ctxSrc; i < 2; i, v = i+1, 20 {
		fs = append(fs, func() int {rt.P("carrier.go:10:19 func-lit")
			return v
		})
	}
	r := fs[0]()
	sink(r)
}

func ctxFileC(ctxSrc int) {rt.P("carrier.go:18:6 ctxFileC")
	var fs []func() int
	for i, v := 0, 10; i < 2; i, v = i+1, ctxSrc {
		fs = append(fs, func() int {rt.P("carrier.go:21:19 func-lit")
			return v
		})
	}
	r := fs[0]()
	sink(r)
}

func ctxFileSE(ctxSrc string) {rt.P("carrier.go:29:6 ctxFileSE")
	var fs []func() string
	for i, v := 0, ctxSrc; i < 2; i, v = i+1, "c20" {
		fs = append(fs, func() string {rt.P("carrier.go:32:19 func-lit")
			return v
		})
	}
	r := fs[0]()
	sinkString(r)
}

func ctxFileSC(ctxSrc string) {rt.P("carrier.go:40:6 ctxFileSC")
	var fs []func() string
	for i, v := 0, "c10"; i < 2; i, v = i+1, ctxSrc {
		fs = append(fs, func() string {rt.P("carrier.go:43:19 func-lit")
			return v
		})
	}
	r := fs[0]()
	sinkString(r)
}
