package main

import rt "github.com/yagihash/rivus-bench/harness/rt/go"

func fixture() {rt.P("fixture.go:5:6 fixture")
	rt.T(1)
	if rt.D() {
		rt.T(2)
	} else if rt.D() {
		rt.T(3)
	} else {
		rt.T(4)
	}
	rt.T(9)
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

func flow_chain_first() {rt.P("fixture.go:19:6 flow_chain_first")
	c := 40
	u := 50
	_ = u
	r := 0
	if c >= 0 && rt.D() {
		r = source()
	} else if rt.D() {
		r = 20
	} else {
		r = 30
	}
	sink(r)
}

func flow_chain_second() {rt.P("fixture.go:34:6 flow_chain_second")
	c := 40
	u := 50
	_ = u
	r := 0
	if c >= 0 && rt.D() {
		r = 10
	} else if rt.D() {
		r = source()
	} else {
		r = 30
	}
	sink(r)
}

func flow_chain_last() {rt.P("fixture.go:49:6 flow_chain_last")
	c := 40
	u := 50
	_ = u
	r := 0
	if c >= 0 && rt.D() {
		r = 10
	} else if rt.D() {
		r = 20
	} else {
		r = source()
	}
	sink(r)
}

func flow_chain_cond() {rt.P("fixture.go:64:6 flow_chain_cond")
	c := source()
	u := 50
	_ = u
	r := 0
	if c >= 0 && rt.D() {
		r = 10
	} else if rt.D() {
		r = 20
	} else {
		r = 30
	}
	sink(r)
}

func flow_chain_first_string() {rt.P("fixture.go:79:6 flow_chain_first_string")
	c := 40
	u := "c50"
	_ = u
	r := ""
	if c >= 0 && rt.D() {
		r = sourceString()
	} else if rt.D() {
		r = "c20"
	} else {
		r = "c30"
	}
	sinkString(r)
}

func flow_chain_second_string() {rt.P("fixture.go:94:6 flow_chain_second_string")
	c := 40
	u := "c50"
	_ = u
	r := ""
	if c >= 0 && rt.D() {
		r = "c10"
	} else if rt.D() {
		r = sourceString()
	} else {
		r = "c30"
	}
	sinkString(r)
}

func flow_chain_last_string() {rt.P("fixture.go:109:6 flow_chain_last_string")
	c := 40
	u := "c50"
	_ = u
	r := ""
	if c >= 0 && rt.D() {
		r = "c10"
	} else if rt.D() {
		r = "c20"
	} else {
		r = sourceString()
	}
	sinkString(r)
}

func flow_chain_cond_string() {rt.P("fixture.go:124:6 flow_chain_cond_string")
	c := source()
	u := "c50"
	_ = u
	r := ""
	if c >= 0 && rt.D() {
		r = "c10"
	} else if rt.D() {
		r = "c20"
	} else {
		r = "c30"
	}
	sinkString(r)
}

func ctrl_1() {rt.P("fixture.go:139:6 ctrl_1")
	c := 40
	u := source()
	_ = u
	r := 0
	if c >= 0 && rt.D() {
		r = 10
	} else if rt.D() {
		r = 20
	} else {
		r = 30
	}
	sink(r)
}

func ctrl_2() {rt.P("fixture.go:154:6 ctrl_2")
	c := 40
	u := sourceString()
	_ = u
	r := ""
	if c >= 0 && rt.D() {
		r = "c10"
	} else if rt.D() {
		r = "c20"
	} else {
		r = "c30"
	}
	sinkString(r)
}

var flowVariants = map[string]func(){
	"flow_chain_first": flow_chain_first,
	"flow_chain_second": flow_chain_second,
	"flow_chain_last": flow_chain_last,
	"flow_chain_cond": flow_chain_cond,
	"flow_chain_first_string": flow_chain_first_string,
	"flow_chain_second_string": flow_chain_second_string,
	"flow_chain_last_string": flow_chain_last_string,
	"flow_chain_cond_string": flow_chain_cond_string,
	"ctrl_1": ctrl_1,
	"ctrl_2": ctrl_2,
}
