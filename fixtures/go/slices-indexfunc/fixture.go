package main

import (
	"slices"

	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func fixture() {rt.P("fixture.go:9:6 fixture")
	rt.T(1)
	s := []int{1, 2, 3}
	pred := func(v int) bool {rt.P("fixture.go:12:10 func-lit")
		rt.T(10)
		if rt.D() {
			rt.T(11)
			return true
		}
		rt.T(12)
		return false
	}
	i := slices.IndexFunc(s, pred)
	rt.T(2)
	_ = i
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

func flow_indexfunc_predicate_neg(v int) bool {rt.P("fixture.go:28:6 flow_indexfunc_predicate_neg")
	if s, ok := any(v).(string); ok {
		return len(s) > 3 && s[3] == '-'
	}
	return any(v).(int) < 0
}

func flow_indexfunc_predicate_seven() int {rt.P("fixture.go:35:6 flow_indexfunc_predicate_seven")
	var z int
	if _, ok := any(z).(string); ok {
		return any("c7").(int)
	}
	return any(7).(int)
}

func flow_indexfunc_predicate() {rt.P("fixture.go:43:6 flow_indexfunc_predicate")
	x := source()
	u := 20
	_ = u
	s := []int{flow_indexfunc_predicate_seven(), x}
	i := slices.IndexFunc(s, func(v int) bool {rt.P("fixture.go:48:27 func-lit")
		return flow_indexfunc_predicate_neg(v)
	})
	sink(i)
}

func flow_indexfunc_predicate_string_neg(v string) bool {rt.P("fixture.go:54:6 flow_indexfunc_predicate_string_neg")
	if s, ok := any(v).(string); ok {
		return len(s) > 3 && s[3] == '-'
	}
	return any(v).(int) < 0
}

func flow_indexfunc_predicate_string_seven() string {rt.P("fixture.go:61:6 flow_indexfunc_predicate_string_seven")
	var z string
	if _, ok := any(z).(string); ok {
		return any("c7").(string)
	}
	return any(7).(string)
}

func flow_indexfunc_predicate_string() {rt.P("fixture.go:69:6 flow_indexfunc_predicate_string")
	x := sourceString()
	u := "c20"
	_ = u
	s := []string{flow_indexfunc_predicate_string_seven(), x}
	i := slices.IndexFunc(s, func(v string) bool {rt.P("fixture.go:74:27 func-lit")
		return flow_indexfunc_predicate_string_neg(v)
	})
	sink(i)
}

func ctrl_1_neg(v int) bool {rt.P("fixture.go:80:6 ctrl_1_neg")
	if s, ok := any(v).(string); ok {
		return len(s) > 3 && s[3] == '-'
	}
	return any(v).(int) < 0
}

func ctrl_1_seven() int {rt.P("fixture.go:87:6 ctrl_1_seven")
	var z int
	if _, ok := any(z).(string); ok {
		return any("c7").(int)
	}
	return any(7).(int)
}

func ctrl_1() {rt.P("fixture.go:95:6 ctrl_1")
	x := 10
	u := source()
	_ = u
	s := []int{ctrl_1_seven(), x}
	i := slices.IndexFunc(s, func(v int) bool {rt.P("fixture.go:100:27 func-lit")
		return ctrl_1_neg(v)
	})
	sink(i)
}

func ctrl_2_neg(v string) bool {rt.P("fixture.go:106:6 ctrl_2_neg")
	if s, ok := any(v).(string); ok {
		return len(s) > 3 && s[3] == '-'
	}
	return any(v).(int) < 0
}

func ctrl_2_seven() string {rt.P("fixture.go:113:6 ctrl_2_seven")
	var z string
	if _, ok := any(z).(string); ok {
		return any("c7").(string)
	}
	return any(7).(string)
}

func ctrl_2() {rt.P("fixture.go:121:6 ctrl_2")
	x := "c10"
	u := sourceString()
	_ = u
	s := []string{ctrl_2_seven(), x}
	i := slices.IndexFunc(s, func(v string) bool {rt.P("fixture.go:126:27 func-lit")
		return ctrl_2_neg(v)
	})
	sink(i)
}

var flowVariants = map[string]func(){
	"flow_indexfunc_predicate": flow_indexfunc_predicate,
	"flow_indexfunc_predicate_string": flow_indexfunc_predicate_string,
	"ctrl_1": ctrl_1,
	"ctrl_2": ctrl_2,
}
