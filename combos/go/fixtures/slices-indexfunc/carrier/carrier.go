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

func CtxPkgI(ctxSrc int) {rt.P("carrier/carrier.go:23:6 CtxPkgI")
	x := ctxSrc
	u := 20
	_ = u
	s := []int{flow_indexfunc_predicate__pkg_seven(), x}
	i := slices.IndexFunc(s, func(v int) bool {rt.P("carrier/carrier.go:28:27 func-lit")
		return flow_indexfunc_predicate__pkg_neg(v)
	})
	sink(i)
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

func CtxPkgC(ctxSrc int) {rt.P("carrier/carrier.go:49:6 CtxPkgC")
	x := 10
	u := ctxSrc
	_ = u
	s := []int{ctrl_1__pkg_seven(), x}
	i := slices.IndexFunc(s, func(v int) bool {rt.P("carrier/carrier.go:54:27 func-lit")
		return ctrl_1__pkg_neg(v)
	})
	sink(i)
}

func flow_indexfunc_predicate_string__pkg_neg(v string) bool {rt.P("carrier/carrier.go:60:6 flow_indexfunc_predicate_string__pkg_neg")
	if s, ok := any(v).(string); ok {
		return len(s) > 3 && s[3] == '-'
	}
	return any(v).(int) < 0
}

func flow_indexfunc_predicate_string__pkg_seven() string {rt.P("carrier/carrier.go:67:6 flow_indexfunc_predicate_string__pkg_seven")
	var z string
	if _, ok := any(z).(string); ok {
		return any("c7").(string)
	}
	return any(7).(string)
}

func CtxPkgSI(ctxSrc string) {rt.P("carrier/carrier.go:75:6 CtxPkgSI")
	x := ctxSrc
	u := "c20"
	_ = u
	s := []string{flow_indexfunc_predicate_string__pkg_seven(), x}
	i := slices.IndexFunc(s, func(v string) bool {rt.P("carrier/carrier.go:80:27 func-lit")
		return flow_indexfunc_predicate_string__pkg_neg(v)
	})
	sink(i)
}

func ctrl_2__pkg_neg(v string) bool {rt.P("carrier/carrier.go:86:6 ctrl_2__pkg_neg")
	if s, ok := any(v).(string); ok {
		return len(s) > 3 && s[3] == '-'
	}
	return any(v).(int) < 0
}

func ctrl_2__pkg_seven() string {rt.P("carrier/carrier.go:93:6 ctrl_2__pkg_seven")
	var z string
	if _, ok := any(z).(string); ok {
		return any("c7").(string)
	}
	return any(7).(string)
}

func CtxPkgSC(ctxSrc string) {rt.P("carrier/carrier.go:101:6 CtxPkgSC")
	x := "c10"
	u := ctxSrc
	_ = u
	s := []string{ctrl_2__pkg_seven(), x}
	i := slices.IndexFunc(s, func(v string) bool {rt.P("carrier/carrier.go:106:27 func-lit")
		return ctrl_2__pkg_neg(v)
	})
	sink(i)
}

func sink(v int) { rt.Sink(v) }
func sinkString(v string) { rt.SinkString(v) }
