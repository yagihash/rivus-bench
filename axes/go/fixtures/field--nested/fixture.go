package main

import rt "github.com/yagihash/rivus-bench/harness/rt/go"

// field--nested: for each type a flow function and its control, which differs from it in one line.

type innerInt struct{ v int }

type outerInt struct{ x, y innerInt }

func flow_int() {rt.P("fixture.go:11:6 flow_int")
	var o outerInt
	o.x.v = source()
	o.y.v = 20
	sink(o.x.v)
}

func ctrl_int() {rt.P("fixture.go:18:6 ctrl_int")
	var o outerInt
	o.x.v = source()
	o.y.v = 20
	sink(o.y.v)
}

type innerString struct{ v string }

type outerString struct{ x, y innerString }

func flow_string() {rt.P("fixture.go:29:6 flow_string")
	var o outerString
	o.x.v = sourceString()
	o.y.v = "c20"
	sinkString(o.x.v)
}

func ctrl_string() {rt.P("fixture.go:36:6 ctrl_string")
	var o outerString
	o.x.v = sourceString()
	o.y.v = "c20"
	sinkString(o.y.v)
}

var flowVariants = map[string]func(){
	"flow_int": flow_int,
	"ctrl_int": ctrl_int,
	"flow_string": flow_string,
	"ctrl_string": ctrl_string,
}
