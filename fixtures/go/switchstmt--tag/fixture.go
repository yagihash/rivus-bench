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

func flow_tag_zero() {rt.P("fixture.go:35:6 flow_tag_zero")
	t := 30 & 1
	u := 40
	_ = u
	if rt.D() {
		t = 1
	}
	r := 0
	switch t {
	case 0:
		r = source()
	case 1:
		r = 20
	}
	sink(r)
}

func flow_tag_one() {rt.P("fixture.go:52:6 flow_tag_one")
	t := 30 & 1
	u := 40
	_ = u
	if rt.D() {
		t = 1
	}
	r := 0
	switch t {
	case 0:
		r = 10
	case 1:
		r = source()
	}
	sink(r)
}

func flow_tag_select() {rt.P("fixture.go:69:6 flow_tag_select")
	t := source() & 1
	u := 40
	_ = u
	if rt.D() {
		t = 1
	}
	r := 0
	switch t {
	case 0:
		r = 10
	case 1:
		r = 20
	}
	sink(r)
}

func flow_tag_zero_string() {rt.P("fixture.go:86:6 flow_tag_zero_string")
	t := 30 & 1
	u := "c40"
	_ = u
	if rt.D() {
		t = 1
	}
	r := ""
	switch t {
	case 0:
		r = sourceString()
	case 1:
		r = "c20"
	}
	sinkString(r)
}

func flow_tag_one_string() {rt.P("fixture.go:103:6 flow_tag_one_string")
	t := 30 & 1
	u := "c40"
	_ = u
	if rt.D() {
		t = 1
	}
	r := ""
	switch t {
	case 0:
		r = "c10"
	case 1:
		r = sourceString()
	}
	sinkString(r)
}

func flow_tag_select_string() {rt.P("fixture.go:120:6 flow_tag_select_string")
	t := source() & 1
	u := "c40"
	_ = u
	if rt.D() {
		t = 1
	}
	r := ""
	switch t {
	case 0:
		r = "c10"
	case 1:
		r = "c20"
	}
	sinkString(r)
}

func ctrl_1() {rt.P("fixture.go:137:6 ctrl_1")
	t := 30 & 1
	u := source()
	_ = u
	if rt.D() {
		t = 1
	}
	r := 0
	switch t {
	case 0:
		r = 10
	case 1:
		r = 20
	}
	sink(r)
}

func ctrl_2() {rt.P("fixture.go:154:6 ctrl_2")
	t := 30 & 1
	u := sourceString()
	_ = u
	if rt.D() {
		t = 1
	}
	r := ""
	switch t {
	case 0:
		r = "c10"
	case 1:
		r = "c20"
	}
	sinkString(r)
}

var flowVariants = map[string]func(){
	"flow_tag_zero": flow_tag_zero,
	"flow_tag_one": flow_tag_one,
	"flow_tag_select": flow_tag_select,
	"flow_tag_zero_string": flow_tag_zero_string,
	"flow_tag_one_string": flow_tag_one_string,
	"flow_tag_select_string": flow_tag_select_string,
	"ctrl_1": ctrl_1,
	"ctrl_2": ctrl_2,
}
