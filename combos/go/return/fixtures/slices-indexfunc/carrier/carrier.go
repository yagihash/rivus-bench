package carrier

import (
	"slices"
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func flow_indexfunc_predicate__pkg_neg(v int) bool {rt.P("carrier/carrier.go:8:6 flow_indexfunc_predicate__pkg_neg")
	if s, ok := any(v).(string); ok {
		return len(s) > 3 && s[3] == '-'
	}
	return any(v).(int) < 0
}

func flow_indexfunc_predicate__pkg_seven() int {rt.P("carrier/carrier.go:15:6 flow_indexfunc_predicate__pkg_seven")
	var z int
	if _, ok := any(z).(string); ok {
		return any("c7").(int)
	}
	return any(7).(int)
}

func CtxPkgI(ctxSrc int) int {rt.P("carrier/carrier.go:23:6 CtxPkgI")
	x := ctxSrc
	u := 20
	_ = u
	s := []int{flow_indexfunc_predicate__pkg_seven(), x}
	i := slices.IndexFunc(s, func(v int) bool {rt.P("carrier/carrier.go:28:27 func-lit")
		return flow_indexfunc_predicate__pkg_neg(v)
	})
	return i
}

func ctrl_1__pkg_neg(v int) bool {rt.P("carrier/carrier.go:34:6 ctrl_1__pkg_neg")
	if s, ok := any(v).(string); ok {
		return len(s) > 3 && s[3] == '-'
	}
	return any(v).(int) < 0
}

func ctrl_1__pkg_seven() int {rt.P("carrier/carrier.go:41:6 ctrl_1__pkg_seven")
	var z int
	if _, ok := any(z).(string); ok {
		return any("c7").(int)
	}
	return any(7).(int)
}

func CtxPkgC(ctxSrc int) int {rt.P("carrier/carrier.go:49:6 CtxPkgC")
	x := 10
	u := ctxSrc
	_ = u
	s := []int{ctrl_1__pkg_seven(), x}
	i := slices.IndexFunc(s, func(v int) bool {rt.P("carrier/carrier.go:54:27 func-lit")
		return ctrl_1__pkg_neg(v)
	})
	return i
}

func sink(v int) { rt.Sink(v) }
func sinkString(v string) { rt.SinkString(v) }
