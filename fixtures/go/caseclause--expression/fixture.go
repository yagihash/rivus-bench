package main

import rt "github.com/yagihash/rivus-bench/harness/rt/go"

// pick answers 1, 2, 3 or 4 from three decisions.
func pick() int {rt.P("fixture.go:6:6 pick")
	if rt.D() {
		return 1
	}
	if rt.D() {
		return 2
	}
	if rt.D() {
		return 3
	}
	return 4
}

func fixture() {rt.P("fixture.go:19:6 fixture")
	rt.T(1)
	switch v := pick(); v {
	case 1:
		rt.T(2)
		fallthrough
	case 2, 3:
		rt.T(3)
	default:
		rt.T(4)
	}
	rt.T(9)
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

func flow_case_match() {rt.P("fixture.go:35:6 flow_case_match")
	t := 0
	k := 30 & 1
	u := 40
	_ = u
	if rt.D() {
		k = 1
	}
	r := 0
	switch t {
	case k:
		r = source()
	default:
		r = 20
	}
	sink(r)
}

func flow_case_default() {rt.P("fixture.go:53:6 flow_case_default")
	t := 0
	k := 30 & 1
	u := 40
	_ = u
	if rt.D() {
		k = 1
	}
	r := 0
	switch t {
	case k:
		r = 10
	default:
		r = source()
	}
	sink(r)
}

func flow_case_expr() {rt.P("fixture.go:71:6 flow_case_expr")
	t := 0
	k := source() & 1
	u := 40
	_ = u
	if rt.D() {
		k = 1
	}
	r := 0
	switch t {
	case k:
		r = 10
	default:
		r = 20
	}
	sink(r)
}

func flow_case_match_string() {rt.P("fixture.go:89:6 flow_case_match_string")
	t := 0
	k := 30 & 1
	u := "c40"
	_ = u
	if rt.D() {
		k = 1
	}
	r := ""
	switch t {
	case k:
		r = sourceString()
	default:
		r = "c20"
	}
	sinkString(r)
}

func flow_case_default_string() {rt.P("fixture.go:107:6 flow_case_default_string")
	t := 0
	k := 30 & 1
	u := "c40"
	_ = u
	if rt.D() {
		k = 1
	}
	r := ""
	switch t {
	case k:
		r = "c10"
	default:
		r = sourceString()
	}
	sinkString(r)
}

func flow_case_expr_string() {rt.P("fixture.go:125:6 flow_case_expr_string")
	t := 0
	k := source() & 1
	u := "c40"
	_ = u
	if rt.D() {
		k = 1
	}
	r := ""
	switch t {
	case k:
		r = "c10"
	default:
		r = "c20"
	}
	sinkString(r)
}

func ctrl_1() {rt.P("fixture.go:143:6 ctrl_1")
	t := 0
	k := 30 & 1
	u := source()
	_ = u
	if rt.D() {
		k = 1
	}
	r := 0
	switch t {
	case k:
		r = 10
	default:
		r = 20
	}
	sink(r)
}

func ctrl_2() {rt.P("fixture.go:161:6 ctrl_2")
	t := 0
	k := 30 & 1
	u := sourceString()
	_ = u
	if rt.D() {
		k = 1
	}
	r := ""
	switch t {
	case k:
		r = "c10"
	default:
		r = "c20"
	}
	sinkString(r)
}

var flowVariants = map[string]func(){
	"flow_case_match": flow_case_match,
	"flow_case_default": flow_case_default,
	"flow_case_expr": flow_case_expr,
	"flow_case_match_string": flow_case_match_string,
	"flow_case_default_string": flow_case_default_string,
	"flow_case_expr_string": flow_case_expr_string,
	"ctrl_1": ctrl_1,
	"ctrl_2": ctrl_2,
}
