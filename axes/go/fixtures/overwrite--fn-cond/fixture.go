package main

import (
	"fmt"

	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

// overwrite--fn-cond: for each type a flow function and its control, which differs from it in one line.

func noteInt(p *int) {rt.P("fixture.go:11:6 noteInt")
	_ = fmt.Sprintf("%v", p)
}

func flow_int() {rt.P("fixture.go:15:6 flow_int")
	x := source()
	noteInt(&x)
	k := 0
	if k > 0 {
		x = 30
	}
	sink(x)
}

func ctrl_int() {rt.P("fixture.go:25:6 ctrl_int")
	x := source()
	noteInt(&x)
	k := 1
	if k > 0 {
		x = 30
	}
	sink(x)
}

func noteString(p *string) {rt.P("fixture.go:35:6 noteString")
	_ = fmt.Sprintf("%v", p)
}

func flow_string() {rt.P("fixture.go:39:6 flow_string")
	x := sourceString()
	noteString(&x)
	k := 0
	if k > 0 {
		x = "c30"
	}
	sinkString(x)
}

func ctrl_string() {rt.P("fixture.go:49:6 ctrl_string")
	x := sourceString()
	noteString(&x)
	k := 1
	if k > 0 {
		x = "c30"
	}
	sinkString(x)
}

var flowVariants = map[string]func(){
	"flow_int": flow_int,
	"ctrl_int": ctrl_int,
	"flow_string": flow_string,
	"ctrl_string": ctrl_string,
}
