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

func CtxPkgE(ctxSrc int) {rt.P("carrier/carrier.go:18:6 CtxPkgE")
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
	sink(hi + lo)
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

func CtxPkgC(ctxSrc int) {rt.P("carrier/carrier.go:44:6 CtxPkgC")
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
	sink(hi + lo)
}

func flowHiflow_builtin_append_string__pkg() string {rt.P("carrier/carrier.go:59:6 flowHiflow_builtin_append_string__pkg")
	var z string
	switch p := any(&z).(type) {
	case *int:
		*p = 100000
	case *string:
		*p = "zz"
	}
	return z
}

func CtxPkgSE(ctxSrc string) {rt.P("carrier/carrier.go:70:6 CtxPkgSE")
	a := ctxSrc
	b := "c20"
	c := "c50"
	u := "c30"
	_ = u
	s := append([]string{}, a)
	t := make([]string, 1)
	copy(t, s)
	hi := max(t[0], b)
	top := flowHiflow_builtin_append_string__pkg()
	lo := min(top, c)
	sinkString(hi + lo)
}

func flowHictrl_2__pkg() string {rt.P("carrier/carrier.go:85:6 flowHictrl_2__pkg")
	var z string
	switch p := any(&z).(type) {
	case *int:
		*p = 100000
	case *string:
		*p = "zz"
	}
	return z
}

func CtxPkgSC(ctxSrc string) {rt.P("carrier/carrier.go:96:6 CtxPkgSC")
	a := "c10"
	b := "c20"
	c := "c50"
	u := ctxSrc
	_ = u
	s := append([]string{}, a)
	t := make([]string, 1)
	copy(t, s)
	hi := max(t[0], b)
	top := flowHictrl_2__pkg()
	lo := min(top, c)
	sinkString(hi + lo)
}

func sink(v int) { rt.Sink(v) }
func sinkString(v string) { rt.SinkString(v) }
