package carrier

import (
	"sort"
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

type flow_sort_moved__xwork_by []int

func (s flow_sort_moved__xwork_by) Len() int {rt.P("lib/carrier/carrier.go:10:36 flow_sort_moved__xwork_by.Len")
	return len(s)
}

func (s flow_sort_moved__xwork_by) Less(i, j int) bool {rt.P("lib/carrier/carrier.go:14:36 flow_sort_moved__xwork_by.Less")
	return s[i] < s[j]
}

func (s flow_sort_moved__xwork_by) Swap(i, j int) {rt.P("lib/carrier/carrier.go:18:36 flow_sort_moved__xwork_by.Swap")
	s[i], s[j] = s[j], s[i]
}

func flow_sort_moved__xwork_big() int {rt.P("lib/carrier/carrier.go:22:6 flow_sort_moved__xwork_big")
	var z int
	if _, ok := any(z).(string); ok {
		return any("zzz").(int)
	}
	return any(100).(int)
}

func CtxXworkE(ctxSrc int) {rt.P("lib/carrier/carrier.go:30:6 CtxXworkE")
	x := ctxSrc
	u := 20
	_ = u
	s := []int{flow_sort_moved__xwork_big(), x}
	b := flow_sort_moved__xwork_by(s)
	sort.Sort(b)
	r := s[0]
	sink(r)
}

type flow_sort_moved_string__xwork_by []string

func (s flow_sort_moved_string__xwork_by) Len() int {rt.P("lib/carrier/carrier.go:43:43 flow_sort_moved_string__xwork_by.Len")
	return len(s)
}

func (s flow_sort_moved_string__xwork_by) Less(i, j int) bool {rt.P("lib/carrier/carrier.go:47:43 flow_sort_moved_string__xwork_by.Less")
	return s[i] < s[j]
}

func (s flow_sort_moved_string__xwork_by) Swap(i, j int) {rt.P("lib/carrier/carrier.go:51:43 flow_sort_moved_string__xwork_by.Swap")
	s[i], s[j] = s[j], s[i]
}

func flow_sort_moved_string__xwork_big() string {rt.P("lib/carrier/carrier.go:55:6 flow_sort_moved_string__xwork_big")
	var z string
	if _, ok := any(z).(string); ok {
		return any("zzz").(string)
	}
	return any(100).(string)
}

func CtxXworkSE(ctxSrc string) {rt.P("lib/carrier/carrier.go:63:6 CtxXworkSE")
	x := ctxSrc
	u := "c20"
	_ = u
	s := []string{flow_sort_moved_string__xwork_big(), x}
	b := flow_sort_moved_string__xwork_by(s)
	sort.Sort(b)
	r := s[0]
	sinkString(r)
}

func sink(v int) { rt.Sink(v) }
func sinkString(v string) { rt.SinkString(v) }
