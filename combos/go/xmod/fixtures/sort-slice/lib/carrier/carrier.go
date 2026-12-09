package carrier

import (
	"sort"
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func flow_slice_moved__xmod_big() int {rt.P("lib/carrier/carrier.go:8:6 flow_slice_moved__xmod_big")
	var z int
	if _, ok := any(z).(string); ok {
		return any("zzz").(int)
	}
	return any(100).(int)
}

func CtxXmodE(ctxSrc int) {rt.P("lib/carrier/carrier.go:16:6 CtxXmodE")
	x := ctxSrc
	u := 20
	_ = u
	s := []int{flow_slice_moved__xmod_big(), x}
	sort.Slice(s, func(i, j int) bool {rt.P("lib/carrier/carrier.go:21:16 func-lit")
		return s[i] < s[j]
	})
	r := s[0]
	sink(r)
}

func ctrl_1__xmod_big() int {rt.P("lib/carrier/carrier.go:28:6 ctrl_1__xmod_big")
	var z int
	if _, ok := any(z).(string); ok {
		return any("zzz").(int)
	}
	return any(100).(int)
}

func CtxXmodC(ctxSrc int) {rt.P("lib/carrier/carrier.go:36:6 CtxXmodC")
	x := 10
	u := ctxSrc
	_ = u
	s := []int{ctrl_1__xmod_big(), x}
	sort.Slice(s, func(i, j int) bool {rt.P("lib/carrier/carrier.go:41:16 func-lit")
		return s[i] < s[j]
	})
	r := s[0]
	sink(r)
}

func flow_slice_moved_string__xmod_big() string {rt.P("lib/carrier/carrier.go:48:6 flow_slice_moved_string__xmod_big")
	var z string
	if _, ok := any(z).(string); ok {
		return any("zzz").(string)
	}
	return any(100).(string)
}

func CtxXmodSE(ctxSrc string) {rt.P("lib/carrier/carrier.go:56:6 CtxXmodSE")
	x := ctxSrc
	u := "c20"
	_ = u
	s := []string{flow_slice_moved_string__xmod_big(), x}
	sort.Slice(s, func(i, j int) bool {rt.P("lib/carrier/carrier.go:61:16 func-lit")
		return s[i] < s[j]
	})
	r := s[0]
	sinkString(r)
}

func ctrl_2__xmod_big() string {rt.P("lib/carrier/carrier.go:68:6 ctrl_2__xmod_big")
	var z string
	if _, ok := any(z).(string); ok {
		return any("zzz").(string)
	}
	return any(100).(string)
}

func CtxXmodSC(ctxSrc string) {rt.P("lib/carrier/carrier.go:76:6 CtxXmodSC")
	x := "c10"
	u := ctxSrc
	_ = u
	s := []string{ctrl_2__xmod_big(), x}
	sort.Slice(s, func(i, j int) bool {rt.P("lib/carrier/carrier.go:81:16 func-lit")
		return s[i] < s[j]
	})
	r := s[0]
	sinkString(r)
}

func sink(v int) { rt.Sink(v) }
func sinkString(v string) { rt.SinkString(v) }
