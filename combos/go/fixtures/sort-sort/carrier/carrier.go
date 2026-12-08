package carrier

import (
	"sort"
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

type flow_sort_moved__pkg_by []int

func (s flow_sort_moved__pkg_by) Len() int {rt.P("carrier/carrier.go:10:34 flow_sort_moved__pkg_by.Len")
	return len(s)
}

func (s flow_sort_moved__pkg_by) Less(i, j int) bool {rt.P("carrier/carrier.go:14:34 flow_sort_moved__pkg_by.Less")
	return s[i] < s[j]
}

func (s flow_sort_moved__pkg_by) Swap(i, j int) {rt.P("carrier/carrier.go:18:34 flow_sort_moved__pkg_by.Swap")
	s[i], s[j] = s[j], s[i]
}

func flow_sort_moved__pkg_big() int {rt.P("carrier/carrier.go:22:6 flow_sort_moved__pkg_big")
	var z int
	if _, ok := any(z).(string); ok {
		return any("zzz").(int)
	}
	return any(100).(int)
}

func CtxPkgE(ctxSrc int) {rt.P("carrier/carrier.go:30:6 CtxPkgE")
	x := ctxSrc
	u := 20
	_ = u
	s := []int{flow_sort_moved__pkg_big(), x}
	b := flow_sort_moved__pkg_by(s)
	sort.Sort(b)
	r := s[0]
	sink(r)
}

type ctrl_1__pkg_by []int

func (s ctrl_1__pkg_by) Len() int {rt.P("carrier/carrier.go:43:25 ctrl_1__pkg_by.Len")
	return len(s)
}

func (s ctrl_1__pkg_by) Less(i, j int) bool {rt.P("carrier/carrier.go:47:25 ctrl_1__pkg_by.Less")
	return s[i] < s[j]
}

func (s ctrl_1__pkg_by) Swap(i, j int) {rt.P("carrier/carrier.go:51:25 ctrl_1__pkg_by.Swap")
	s[i], s[j] = s[j], s[i]
}

func ctrl_1__pkg_big() int {rt.P("carrier/carrier.go:55:6 ctrl_1__pkg_big")
	var z int
	if _, ok := any(z).(string); ok {
		return any("zzz").(int)
	}
	return any(100).(int)
}

func CtxPkgC(ctxSrc int) {rt.P("carrier/carrier.go:63:6 CtxPkgC")
	x := 10
	u := ctxSrc
	_ = u
	s := []int{ctrl_1__pkg_big(), x}
	b := ctrl_1__pkg_by(s)
	sort.Sort(b)
	r := s[0]
	sink(r)
}

type flow_sort_moved_string__pkg_by []string

func (s flow_sort_moved_string__pkg_by) Len() int {rt.P("carrier/carrier.go:76:41 flow_sort_moved_string__pkg_by.Len")
	return len(s)
}

func (s flow_sort_moved_string__pkg_by) Less(i, j int) bool {rt.P("carrier/carrier.go:80:41 flow_sort_moved_string__pkg_by.Less")
	return s[i] < s[j]
}

func (s flow_sort_moved_string__pkg_by) Swap(i, j int) {rt.P("carrier/carrier.go:84:41 flow_sort_moved_string__pkg_by.Swap")
	s[i], s[j] = s[j], s[i]
}

func flow_sort_moved_string__pkg_big() string {rt.P("carrier/carrier.go:88:6 flow_sort_moved_string__pkg_big")
	var z string
	if _, ok := any(z).(string); ok {
		return any("zzz").(string)
	}
	return any(100).(string)
}

func CtxPkgSE(ctxSrc string) {rt.P("carrier/carrier.go:96:6 CtxPkgSE")
	x := ctxSrc
	u := "c20"
	_ = u
	s := []string{flow_sort_moved_string__pkg_big(), x}
	b := flow_sort_moved_string__pkg_by(s)
	sort.Sort(b)
	r := s[0]
	sinkString(r)
}

type ctrl_2__pkg_by []string

func (s ctrl_2__pkg_by) Len() int {rt.P("carrier/carrier.go:109:25 ctrl_2__pkg_by.Len")
	return len(s)
}

func (s ctrl_2__pkg_by) Less(i, j int) bool {rt.P("carrier/carrier.go:113:25 ctrl_2__pkg_by.Less")
	return s[i] < s[j]
}

func (s ctrl_2__pkg_by) Swap(i, j int) {rt.P("carrier/carrier.go:117:25 ctrl_2__pkg_by.Swap")
	s[i], s[j] = s[j], s[i]
}

func ctrl_2__pkg_big() string {rt.P("carrier/carrier.go:121:6 ctrl_2__pkg_big")
	var z string
	if _, ok := any(z).(string); ok {
		return any("zzz").(string)
	}
	return any(100).(string)
}

func CtxPkgSC(ctxSrc string) {rt.P("carrier/carrier.go:129:6 CtxPkgSC")
	x := "c10"
	u := ctxSrc
	_ = u
	s := []string{ctrl_2__pkg_big(), x}
	b := ctrl_2__pkg_by(s)
	sort.Sort(b)
	r := s[0]
	sinkString(r)
}

func sink(v int) { rt.Sink(v) }
func sinkString(v string) { rt.SinkString(v) }
