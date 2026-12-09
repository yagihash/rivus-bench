package carrier

import (
	"sort"
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

type flow_sort_moved__xmod_by []int

func (s flow_sort_moved__xmod_by) Len() int {rt.P("lib/carrier/carrier.go:10:35 flow_sort_moved__xmod_by.Len")
	return len(s)
}

func (s flow_sort_moved__xmod_by) Less(i, j int) bool {rt.P("lib/carrier/carrier.go:14:35 flow_sort_moved__xmod_by.Less")
	return s[i] < s[j]
}

func (s flow_sort_moved__xmod_by) Swap(i, j int) {rt.P("lib/carrier/carrier.go:18:35 flow_sort_moved__xmod_by.Swap")
	s[i], s[j] = s[j], s[i]
}

func flow_sort_moved__xmod_big() int {rt.P("lib/carrier/carrier.go:22:6 flow_sort_moved__xmod_big")
	var z int
	if _, ok := any(z).(string); ok {
		return any("zzz").(int)
	}
	return any(100).(int)
}

func CtxXmodE(ctxSrc int) {rt.P("lib/carrier/carrier.go:30:6 CtxXmodE")
	x := ctxSrc
	u := 20
	_ = u
	s := []int{flow_sort_moved__xmod_big(), x}
	b := flow_sort_moved__xmod_by(s)
	sort.Sort(b)
	r := s[0]
	sink(r)
}

type ctrl_1__xmod_by []int

func (s ctrl_1__xmod_by) Len() int {rt.P("lib/carrier/carrier.go:43:26 ctrl_1__xmod_by.Len")
	return len(s)
}

func (s ctrl_1__xmod_by) Less(i, j int) bool {rt.P("lib/carrier/carrier.go:47:26 ctrl_1__xmod_by.Less")
	return s[i] < s[j]
}

func (s ctrl_1__xmod_by) Swap(i, j int) {rt.P("lib/carrier/carrier.go:51:26 ctrl_1__xmod_by.Swap")
	s[i], s[j] = s[j], s[i]
}

func ctrl_1__xmod_big() int {rt.P("lib/carrier/carrier.go:55:6 ctrl_1__xmod_big")
	var z int
	if _, ok := any(z).(string); ok {
		return any("zzz").(int)
	}
	return any(100).(int)
}

func CtxXmodC(ctxSrc int) {rt.P("lib/carrier/carrier.go:63:6 CtxXmodC")
	x := 10
	u := ctxSrc
	_ = u
	s := []int{ctrl_1__xmod_big(), x}
	b := ctrl_1__xmod_by(s)
	sort.Sort(b)
	r := s[0]
	sink(r)
}

type flow_sort_moved_string__xmod_by []string

func (s flow_sort_moved_string__xmod_by) Len() int {rt.P("lib/carrier/carrier.go:76:42 flow_sort_moved_string__xmod_by.Len")
	return len(s)
}

func (s flow_sort_moved_string__xmod_by) Less(i, j int) bool {rt.P("lib/carrier/carrier.go:80:42 flow_sort_moved_string__xmod_by.Less")
	return s[i] < s[j]
}

func (s flow_sort_moved_string__xmod_by) Swap(i, j int) {rt.P("lib/carrier/carrier.go:84:42 flow_sort_moved_string__xmod_by.Swap")
	s[i], s[j] = s[j], s[i]
}

func flow_sort_moved_string__xmod_big() string {rt.P("lib/carrier/carrier.go:88:6 flow_sort_moved_string__xmod_big")
	var z string
	if _, ok := any(z).(string); ok {
		return any("zzz").(string)
	}
	return any(100).(string)
}

func CtxXmodSE(ctxSrc string) {rt.P("lib/carrier/carrier.go:96:6 CtxXmodSE")
	x := ctxSrc
	u := "c20"
	_ = u
	s := []string{flow_sort_moved_string__xmod_big(), x}
	b := flow_sort_moved_string__xmod_by(s)
	sort.Sort(b)
	r := s[0]
	sinkString(r)
}

type ctrl_2__xmod_by []string

func (s ctrl_2__xmod_by) Len() int {rt.P("lib/carrier/carrier.go:109:26 ctrl_2__xmod_by.Len")
	return len(s)
}

func (s ctrl_2__xmod_by) Less(i, j int) bool {rt.P("lib/carrier/carrier.go:113:26 ctrl_2__xmod_by.Less")
	return s[i] < s[j]
}

func (s ctrl_2__xmod_by) Swap(i, j int) {rt.P("lib/carrier/carrier.go:117:26 ctrl_2__xmod_by.Swap")
	s[i], s[j] = s[j], s[i]
}

func ctrl_2__xmod_big() string {rt.P("lib/carrier/carrier.go:121:6 ctrl_2__xmod_big")
	var z string
	if _, ok := any(z).(string); ok {
		return any("zzz").(string)
	}
	return any(100).(string)
}

func CtxXmodSC(ctxSrc string) {rt.P("lib/carrier/carrier.go:129:6 CtxXmodSC")
	x := "c10"
	u := ctxSrc
	_ = u
	s := []string{ctrl_2__xmod_big(), x}
	b := ctrl_2__xmod_by(s)
	sort.Sort(b)
	r := s[0]
	sinkString(r)
}

func sink(v int) { rt.Sink(v) }
func sinkString(v string) { rt.SinkString(v) }
