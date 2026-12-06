package main

import rt "github.com/yagihash/rivus-bench/harness/rt/go"

func fixture() {rt.P("fixture.go:5:6 fixture")
	rt.T(1)
	for n := 0; n < 2 && rt.D(); n++ {
		rt.T(2)
	}
	rt.T(9)
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

func flow_body() {rt.P("fixture.go:15:6 flow_body")
	n := 30 & 3
	r := 20
	a := source()
	u := 40
	_ = u
	for i := 0; i < n && rt.D(); i++ {
		r = a
	}
	sink(r)
}

func flow_skipped() {rt.P("fixture.go:27:6 flow_skipped")
	n := 30 & 3
	r := source()
	a := 10
	u := 40
	_ = u
	for i := 0; i < n && rt.D(); i++ {
		r = a
	}
	sink(r)
}

func flow_count() {rt.P("fixture.go:39:6 flow_count")
	n := source() & 3
	r := 20
	a := 10
	u := 40
	_ = u
	for i := 0; i < n && rt.D(); i++ {
		r = a
	}
	sink(r)
}

func flow_body_string() {rt.P("fixture.go:51:6 flow_body_string")
	n := 30 & 3
	r := "c20"
	a := sourceString()
	u := "c40"
	_ = u
	for i := 0; i < n && rt.D(); i++ {
		r = a
	}
	sinkString(r)
}

func flow_skipped_string() {rt.P("fixture.go:63:6 flow_skipped_string")
	n := 30 & 3
	r := sourceString()
	a := "c10"
	u := "c40"
	_ = u
	for i := 0; i < n && rt.D(); i++ {
		r = a
	}
	sinkString(r)
}

func flow_count_string() {rt.P("fixture.go:75:6 flow_count_string")
	n := source() & 3
	r := "c20"
	a := "c10"
	u := "c40"
	_ = u
	for i := 0; i < n && rt.D(); i++ {
		r = a
	}
	sinkString(r)
}

func ctrl_1() {rt.P("fixture.go:87:6 ctrl_1")
	n := 30 & 3
	r := 20
	a := 10
	u := source()
	_ = u
	for i := 0; i < n && rt.D(); i++ {
		r = a
	}
	sink(r)
}

func ctrl_2() {rt.P("fixture.go:99:6 ctrl_2")
	n := 30 & 3
	r := "c20"
	a := "c10"
	u := sourceString()
	_ = u
	for i := 0; i < n && rt.D(); i++ {
		r = a
	}
	sinkString(r)
}

var flowVariants = map[string]func(){
	"flow_body": flow_body,
	"flow_skipped": flow_skipped,
	"flow_count": flow_count,
	"flow_body_string": flow_body_string,
	"flow_skipped_string": flow_skipped_string,
	"flow_count_string": flow_count_string,
	"ctrl_1": ctrl_1,
	"ctrl_2": ctrl_2,
}
