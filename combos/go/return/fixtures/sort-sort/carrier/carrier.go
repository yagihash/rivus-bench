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

func CtxPkgE(ctxSrc int) int {rt.P("carrier/carrier.go:30:6 CtxPkgE")
	x := ctxSrc
	u := 20
	_ = u
	s := []int{flow_sort_moved__pkg_big(), x}
	b := flow_sort_moved__pkg_by(s)
	sort.Sort(b)
	r := s[0]
	return r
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

func CtxPkgC(ctxSrc int) int {rt.P("carrier/carrier.go:63:6 CtxPkgC")
	x := 10
	u := ctxSrc
	_ = u
	s := []int{ctrl_1__pkg_big(), x}
	b := ctrl_1__pkg_by(s)
	sort.Sort(b)
	r := s[0]
	return r
}

func sink(v int) { rt.Sink(v) }
func sinkString(v string) { rt.SinkString(v) }
