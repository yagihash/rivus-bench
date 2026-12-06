package main

import (
	"slices"

	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func fixture() {rt.P("fixture.go:9:6 fixture")
	rt.T(1)
	s := []int{3, 1, 2}
	cmp := func(a, b int) int {rt.P("fixture.go:12:9 func-lit")
		rt.T(10)
		if rt.D() {
			rt.T(11)
			return -1
		}
		rt.T(12)
		return 1
	}
	slices.SortFunc(s, cmp)
	rt.T(2)
	_ = slices.IsSortedFunc(s, cmp)
	rt.T(3)
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

func flow_sortfunc_moved_big() int {rt.P("fixture.go:29:6 flow_sortfunc_moved_big")
	var z int
	if _, ok := any(z).(string); ok {
		return any("zzz").(int)
	}
	return any(100).(int)
}

func flow_sortfunc_moved() {rt.P("fixture.go:37:6 flow_sortfunc_moved")
	x := source()
	u := 20
	_ = u
	s := []int{flow_sortfunc_moved_big(), x}
	slices.SortFunc(s, func(a, b int) int {rt.P("fixture.go:42:21 func-lit")
		if a < b {
			return -1
		}
		if a > b {
			return 1
		}
		return 0
	})
	r := s[0]
	sink(r)
}

func flow_sortfunc_moved_string_big() string {rt.P("fixture.go:55:6 flow_sortfunc_moved_string_big")
	var z string
	if _, ok := any(z).(string); ok {
		return any("zzz").(string)
	}
	return any(100).(string)
}

func flow_sortfunc_moved_string() {rt.P("fixture.go:63:6 flow_sortfunc_moved_string")
	x := sourceString()
	u := "c20"
	_ = u
	s := []string{flow_sortfunc_moved_string_big(), x}
	slices.SortFunc(s, func(a, b string) int {rt.P("fixture.go:68:21 func-lit")
		if a < b {
			return -1
		}
		if a > b {
			return 1
		}
		return 0
	})
	r := s[0]
	sinkString(r)
}

func ctrl_1_big() int {rt.P("fixture.go:81:6 ctrl_1_big")
	var z int
	if _, ok := any(z).(string); ok {
		return any("zzz").(int)
	}
	return any(100).(int)
}

func ctrl_1() {rt.P("fixture.go:89:6 ctrl_1")
	x := 10
	u := source()
	_ = u
	s := []int{ctrl_1_big(), x}
	slices.SortFunc(s, func(a, b int) int {rt.P("fixture.go:94:21 func-lit")
		if a < b {
			return -1
		}
		if a > b {
			return 1
		}
		return 0
	})
	r := s[0]
	sink(r)
}

func ctrl_2_big() string {rt.P("fixture.go:107:6 ctrl_2_big")
	var z string
	if _, ok := any(z).(string); ok {
		return any("zzz").(string)
	}
	return any(100).(string)
}

func ctrl_2() {rt.P("fixture.go:115:6 ctrl_2")
	x := "c10"
	u := sourceString()
	_ = u
	s := []string{ctrl_2_big(), x}
	slices.SortFunc(s, func(a, b string) int {rt.P("fixture.go:120:21 func-lit")
		if a < b {
			return -1
		}
		if a > b {
			return 1
		}
		return 0
	})
	r := s[0]
	sinkString(r)
}

var flowVariants = map[string]func(){
	"flow_sortfunc_moved": flow_sortfunc_moved,
	"flow_sortfunc_moved_string": flow_sortfunc_moved_string,
	"ctrl_1": ctrl_1,
	"ctrl_2": ctrl_2,
}
