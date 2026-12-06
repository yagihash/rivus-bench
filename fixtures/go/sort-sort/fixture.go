package main

import (
	"sort"

	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

type S []int

func (s S) Len() int {rt.P("fixture.go:11:12 S.Len")
	rt.T(10)
	return len(s)
}

func (s S) Less(i, j int) bool {rt.P("fixture.go:16:12 S.Less")
	rt.T(11)
	if rt.D() {
		rt.T(12)
		return true
	}
	rt.T(13)
	return false
}

func (s S) Swap(i, j int) {rt.P("fixture.go:26:12 S.Swap")
	rt.T(14)
	s[i], s[j] = s[j], s[i]
}

func fixture() {rt.P("fixture.go:31:6 fixture")
	rt.T(1)
	s := S{3, 1, 2}
	sort.Sort(s)
	rt.T(2)
	sort.Stable(s)
	rt.T(3)
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

type flow_sort_moved_by []int

func (s flow_sort_moved_by) Len() int {rt.P("fixture.go:44:29 flow_sort_moved_by.Len")
	return len(s)
}

func (s flow_sort_moved_by) Less(i, j int) bool {rt.P("fixture.go:48:29 flow_sort_moved_by.Less")
	return s[i] < s[j]
}

func (s flow_sort_moved_by) Swap(i, j int) {rt.P("fixture.go:52:29 flow_sort_moved_by.Swap")
	s[i], s[j] = s[j], s[i]
}

func flow_sort_moved_big() int {rt.P("fixture.go:56:6 flow_sort_moved_big")
	var z int
	if _, ok := any(z).(string); ok {
		return any("zzz").(int)
	}
	return any(100).(int)
}

func flow_sort_moved() {rt.P("fixture.go:64:6 flow_sort_moved")
	x := source()
	u := 20
	_ = u
	s := []int{flow_sort_moved_big(), x}
	b := flow_sort_moved_by(s)
	sort.Sort(b)
	r := s[0]
	sink(r)
}

type flow_sort_moved_string_by []string

func (s flow_sort_moved_string_by) Len() int {rt.P("fixture.go:77:36 flow_sort_moved_string_by.Len")
	return len(s)
}

func (s flow_sort_moved_string_by) Less(i, j int) bool {rt.P("fixture.go:81:36 flow_sort_moved_string_by.Less")
	return s[i] < s[j]
}

func (s flow_sort_moved_string_by) Swap(i, j int) {rt.P("fixture.go:85:36 flow_sort_moved_string_by.Swap")
	s[i], s[j] = s[j], s[i]
}

func flow_sort_moved_string_big() string {rt.P("fixture.go:89:6 flow_sort_moved_string_big")
	var z string
	if _, ok := any(z).(string); ok {
		return any("zzz").(string)
	}
	return any(100).(string)
}

func flow_sort_moved_string() {rt.P("fixture.go:97:6 flow_sort_moved_string")
	x := sourceString()
	u := "c20"
	_ = u
	s := []string{flow_sort_moved_string_big(), x}
	b := flow_sort_moved_string_by(s)
	sort.Sort(b)
	r := s[0]
	sinkString(r)
}

type ctrl_1_by []int

func (s ctrl_1_by) Len() int {rt.P("fixture.go:110:20 ctrl_1_by.Len")
	return len(s)
}

func (s ctrl_1_by) Less(i, j int) bool {rt.P("fixture.go:114:20 ctrl_1_by.Less")
	return s[i] < s[j]
}

func (s ctrl_1_by) Swap(i, j int) {rt.P("fixture.go:118:20 ctrl_1_by.Swap")
	s[i], s[j] = s[j], s[i]
}

func ctrl_1_big() int {rt.P("fixture.go:122:6 ctrl_1_big")
	var z int
	if _, ok := any(z).(string); ok {
		return any("zzz").(int)
	}
	return any(100).(int)
}

func ctrl_1() {rt.P("fixture.go:130:6 ctrl_1")
	x := 10
	u := source()
	_ = u
	s := []int{ctrl_1_big(), x}
	b := ctrl_1_by(s)
	sort.Sort(b)
	r := s[0]
	sink(r)
}

type ctrl_2_by []string

func (s ctrl_2_by) Len() int {rt.P("fixture.go:143:20 ctrl_2_by.Len")
	return len(s)
}

func (s ctrl_2_by) Less(i, j int) bool {rt.P("fixture.go:147:20 ctrl_2_by.Less")
	return s[i] < s[j]
}

func (s ctrl_2_by) Swap(i, j int) {rt.P("fixture.go:151:20 ctrl_2_by.Swap")
	s[i], s[j] = s[j], s[i]
}

func ctrl_2_big() string {rt.P("fixture.go:155:6 ctrl_2_big")
	var z string
	if _, ok := any(z).(string); ok {
		return any("zzz").(string)
	}
	return any(100).(string)
}

func ctrl_2() {rt.P("fixture.go:163:6 ctrl_2")
	x := "c10"
	u := sourceString()
	_ = u
	s := []string{ctrl_2_big(), x}
	b := ctrl_2_by(s)
	sort.Sort(b)
	r := s[0]
	sinkString(r)
}

var flowVariants = map[string]func(){
	"flow_sort_moved": flow_sort_moved,
	"flow_sort_moved_string": flow_sort_moved_string,
	"ctrl_1": ctrl_1,
	"ctrl_2": ctrl_2,
}
