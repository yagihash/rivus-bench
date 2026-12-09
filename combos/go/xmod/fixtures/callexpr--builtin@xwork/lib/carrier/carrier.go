package carrier

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func flowHiflow_builtin_append__xwork() int {rt.P("lib/carrier/carrier.go:7:6 flowHiflow_builtin_append__xwork")
	var z int
	switch p := any(&z).(type) {
	case *int:
		*p = 100000
	case *string:
		*p = "zz"
	}
	return z
}

func CtxXworkE(ctxSrc int) {rt.P("lib/carrier/carrier.go:18:6 CtxXworkE")
	a := ctxSrc
	b := 20
	c := 50
	u := 30
	_ = u
	s := append([]int{}, a)
	t := make([]int, 1)
	copy(t, s)
	hi := max(t[0], b)
	top := flowHiflow_builtin_append__xwork()
	lo := min(top, c)
	sink(hi + lo)
}

func flowHiflow_builtin_append_string__xwork() string {rt.P("lib/carrier/carrier.go:33:6 flowHiflow_builtin_append_string__xwork")
	var z string
	switch p := any(&z).(type) {
	case *int:
		*p = 100000
	case *string:
		*p = "zz"
	}
	return z
}

func CtxXworkSE(ctxSrc string) {rt.P("lib/carrier/carrier.go:44:6 CtxXworkSE")
	a := ctxSrc
	b := "c20"
	c := "c50"
	u := "c30"
	_ = u
	s := append([]string{}, a)
	t := make([]string, 1)
	copy(t, s)
	hi := max(t[0], b)
	top := flowHiflow_builtin_append_string__xwork()
	lo := min(top, c)
	sinkString(hi + lo)
}

func sink(v int) { rt.Sink(v) }
func sinkString(v string) { rt.SinkString(v) }
