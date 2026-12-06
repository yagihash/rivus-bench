package main

import (
	"sort"

	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func fixture() {rt.P("fixture.go:9:6 fixture")
	rt.T(1)
	s := []int{3, 1, 2}
	less := func(i, j int) bool {rt.P("fixture.go:12:10 func-lit")
		rt.T(10)
		if rt.D() {
			rt.T(11)
			return true
		}
		rt.T(12)
		return false
	}
	sort.Slice(s, less)
	rt.T(2)
	sort.SliceStable(s, less)
	rt.T(3)
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

func flow_slice_moved_big() int {rt.P("fixture.go:29:6 flow_slice_moved_big")
	var z int
	if _, ok := any(z).(string); ok {
		return any("zzz").(int)
	}
	return any(100).(int)
}

func flow_slice_moved() {rt.P("fixture.go:37:6 flow_slice_moved")
	x := source()
	u := 20
	_ = u
	s := []int{flow_slice_moved_big(), x}
	sort.Slice(s, func(i, j int) bool {rt.P("fixture.go:42:16 func-lit")
		return s[i] < s[j]
	})
	r := s[0]
	sink(r)
}

func flow_slice_moved_string_big() string {rt.P("fixture.go:49:6 flow_slice_moved_string_big")
	var z string
	if _, ok := any(z).(string); ok {
		return any("zzz").(string)
	}
	return any(100).(string)
}

func flow_slice_moved_string() {rt.P("fixture.go:57:6 flow_slice_moved_string")
	x := sourceString()
	u := "c20"
	_ = u
	s := []string{flow_slice_moved_string_big(), x}
	sort.Slice(s, func(i, j int) bool {rt.P("fixture.go:62:16 func-lit")
		return s[i] < s[j]
	})
	r := s[0]
	sinkString(r)
}

func ctrl_1_big() int {rt.P("fixture.go:69:6 ctrl_1_big")
	var z int
	if _, ok := any(z).(string); ok {
		return any("zzz").(int)
	}
	return any(100).(int)
}

func ctrl_1() {rt.P("fixture.go:77:6 ctrl_1")
	x := 10
	u := source()
	_ = u
	s := []int{ctrl_1_big(), x}
	sort.Slice(s, func(i, j int) bool {rt.P("fixture.go:82:16 func-lit")
		return s[i] < s[j]
	})
	r := s[0]
	sink(r)
}

func ctrl_2_big() string {rt.P("fixture.go:89:6 ctrl_2_big")
	var z string
	if _, ok := any(z).(string); ok {
		return any("zzz").(string)
	}
	return any(100).(string)
}

func ctrl_2() {rt.P("fixture.go:97:6 ctrl_2")
	x := "c10"
	u := sourceString()
	_ = u
	s := []string{ctrl_2_big(), x}
	sort.Slice(s, func(i, j int) bool {rt.P("fixture.go:102:16 func-lit")
		return s[i] < s[j]
	})
	r := s[0]
	sinkString(r)
}

var flowVariants = map[string]func(){
	"flow_slice_moved": flow_slice_moved,
	"flow_slice_moved_string": flow_slice_moved_string,
	"ctrl_1": ctrl_1,
	"ctrl_2": ctrl_2,
}
