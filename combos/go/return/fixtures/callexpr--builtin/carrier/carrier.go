package carrier

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func flowHiflow_builtin_append__pkg() int {rt.P("carrier/carrier.go:7:6 flowHiflow_builtin_append__pkg")
	var z int
	switch p := any(&z).(type) {
	case *int:
		*p = 100000
	case *string:
		*p = "zz"
	}
	return z
}

func CtxPkgE(ctxSrc int) int {rt.P("carrier/carrier.go:18:6 CtxPkgE")
	a := ctxSrc
	b := 20
	c := 50
	u := 30
	_ = u
	s := append([]int{}, a)
	t := make([]int, 1)
	copy(t, s)
	hi := max(t[0], b)
	top := flowHiflow_builtin_append__pkg()
	lo := min(top, c)
	return hi + lo
}

func flowHictrl_1__pkg() int {rt.P("carrier/carrier.go:33:6 flowHictrl_1__pkg")
	var z int
	switch p := any(&z).(type) {
	case *int:
		*p = 100000
	case *string:
		*p = "zz"
	}
	return z
}

func CtxPkgC(ctxSrc int) int {rt.P("carrier/carrier.go:44:6 CtxPkgC")
	a := 10
	b := 20
	c := 50
	u := ctxSrc
	_ = u
	s := append([]int{}, a)
	t := make([]int, 1)
	copy(t, s)
	hi := max(t[0], b)
	top := flowHictrl_1__pkg()
	lo := min(top, c)
	return hi + lo
}

func sink(v int) { rt.Sink(v) }
func sinkString(v string) { rt.SinkString(v) }
