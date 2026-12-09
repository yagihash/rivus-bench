package carrier

import (
	"slices"
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func flow_indexfunc_predicate__xmod_neg(v int) bool {rt.P("lib/carrier/carrier.go:8:6 flow_indexfunc_predicate__xmod_neg")
	if s, ok := any(v).(string); ok {
		return len(s) > 3 && s[3] == '-'
	}
	return any(v).(int) < 0
}

func flow_indexfunc_predicate__xmod_seven() int {rt.P("lib/carrier/carrier.go:15:6 flow_indexfunc_predicate__xmod_seven")
	var z int
	if _, ok := any(z).(string); ok {
		return any("c7").(int)
	}
	return any(7).(int)
}

func CtxXmodI(ctxSrc int) {rt.P("lib/carrier/carrier.go:23:6 CtxXmodI")
	x := ctxSrc
	u := 20
	_ = u
	s := []int{flow_indexfunc_predicate__xmod_seven(), x}
	i := slices.IndexFunc(s, func(v int) bool {rt.P("lib/carrier/carrier.go:28:27 func-lit")
		return flow_indexfunc_predicate__xmod_neg(v)
	})
	sink(i)
}

func ctrl_1__xmod_neg(v int) bool {rt.P("lib/carrier/carrier.go:34:6 ctrl_1__xmod_neg")
	if s, ok := any(v).(string); ok {
		return len(s) > 3 && s[3] == '-'
	}
	return any(v).(int) < 0
}

func ctrl_1__xmod_seven() int {rt.P("lib/carrier/carrier.go:41:6 ctrl_1__xmod_seven")
	var z int
	if _, ok := any(z).(string); ok {
		return any("c7").(int)
	}
	return any(7).(int)
}

func CtxXmodC(ctxSrc int) {rt.P("lib/carrier/carrier.go:49:6 CtxXmodC")
	x := 10
	u := ctxSrc
	_ = u
	s := []int{ctrl_1__xmod_seven(), x}
	i := slices.IndexFunc(s, func(v int) bool {rt.P("lib/carrier/carrier.go:54:27 func-lit")
		return ctrl_1__xmod_neg(v)
	})
	sink(i)
}

func flow_indexfunc_predicate_string__xmod_neg(v string) bool {rt.P("lib/carrier/carrier.go:60:6 flow_indexfunc_predicate_string__xmod_neg")
	if s, ok := any(v).(string); ok {
		return len(s) > 3 && s[3] == '-'
	}
	return any(v).(int) < 0
}

func flow_indexfunc_predicate_string__xmod_seven() string {rt.P("lib/carrier/carrier.go:67:6 flow_indexfunc_predicate_string__xmod_seven")
	var z string
	if _, ok := any(z).(string); ok {
		return any("c7").(string)
	}
	return any(7).(string)
}

func CtxXmodSI(ctxSrc string) {rt.P("lib/carrier/carrier.go:75:6 CtxXmodSI")
	x := ctxSrc
	u := "c20"
	_ = u
	s := []string{flow_indexfunc_predicate_string__xmod_seven(), x}
	i := slices.IndexFunc(s, func(v string) bool {rt.P("lib/carrier/carrier.go:80:27 func-lit")
		return flow_indexfunc_predicate_string__xmod_neg(v)
	})
	sink(i)
}

func ctrl_2__xmod_neg(v string) bool {rt.P("lib/carrier/carrier.go:86:6 ctrl_2__xmod_neg")
	if s, ok := any(v).(string); ok {
		return len(s) > 3 && s[3] == '-'
	}
	return any(v).(int) < 0
}

func ctrl_2__xmod_seven() string {rt.P("lib/carrier/carrier.go:93:6 ctrl_2__xmod_seven")
	var z string
	if _, ok := any(z).(string); ok {
		return any("c7").(string)
	}
	return any(7).(string)
}

func CtxXmodSC(ctxSrc string) {rt.P("lib/carrier/carrier.go:101:6 CtxXmodSC")
	x := "c10"
	u := ctxSrc
	_ = u
	s := []string{ctrl_2__xmod_seven(), x}
	i := slices.IndexFunc(s, func(v string) bool {rt.P("lib/carrier/carrier.go:106:27 func-lit")
		return ctrl_2__xmod_neg(v)
	})
	sink(i)
}

func sink(v int) { rt.Sink(v) }
func sinkString(v string) { rt.SinkString(v) }
