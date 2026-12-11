package main

import rt "github.com/yagihash/rivus-bench/harness/rt/go"

// overwrite--ref: for each type a flow function and its control, which differs from it in one line.

func setInt(p *int, v int) {rt.P("fixture.go:7:6 setInt")
	*p = v
}

func flow_int() {rt.P("fixture.go:11:6 flow_int")
	x, y := source(), 20
	setInt(&y, 30)
	sink(x)
	_ = y
}

func ctrl_int() {rt.P("fixture.go:18:6 ctrl_int")
	x, y := source(), 20
	setInt(&x, 30)
	sink(x)
	_ = y
}

func setString(p *string, v string) {rt.P("fixture.go:25:6 setString")
	*p = v
}

func flow_string() {rt.P("fixture.go:29:6 flow_string")
	x, y := sourceString(), "c20"
	setString(&y, "c30")
	sinkString(x)
	_ = y
}

func ctrl_string() {rt.P("fixture.go:36:6 ctrl_string")
	x, y := sourceString(), "c20"
	setString(&x, "c30")
	sinkString(x)
	_ = y
}

var flowVariants = map[string]func(){
	"flow_int": flow_int,
	"ctrl_int": ctrl_int,
	"flow_string": flow_string,
	"ctrl_string": ctrl_string,
}
