package main

import rt "github.com/yagihash/rivus-bench/harness/rt/go"

// alias--call: for each type a flow function and its control, which differs from it in one line.

func setInt(p *int, v int) {rt.P("fixture.go:7:6 setInt")
	*p = v
}

func flow_int() {rt.P("fixture.go:11:6 flow_int")
	a := 20
	b := 30
	setInt(&a, source())
	_ = b
	sink(a)
}

func ctrl_int() {rt.P("fixture.go:19:6 ctrl_int")
	a := 20
	b := 30
	setInt(&a, source())
	_ = b
	sink(b)
}

func setString(p *string, v string) {rt.P("fixture.go:27:6 setString")
	*p = v
}

func flow_string() {rt.P("fixture.go:31:6 flow_string")
	a := "c20"
	b := "c30"
	setString(&a, sourceString())
	_ = b
	sinkString(a)
}

func ctrl_string() {rt.P("fixture.go:39:6 ctrl_string")
	a := "c20"
	b := "c30"
	setString(&a, sourceString())
	_ = b
	sinkString(b)
}

var flowVariants = map[string]func(){
	"flow_int": flow_int,
	"ctrl_int": ctrl_int,
	"flow_string": flow_string,
	"ctrl_string": ctrl_string,
}
