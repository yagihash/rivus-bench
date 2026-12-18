package main

import (
	"fmt"

	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

// overwrite--fmt-copy: for each type a flow function and its control, which differs from it in one line.

func flow_int() {rt.P("fixture.go:11:6 flow_int")
	x := source()
	_ = fmt.Sprint(&x)
	y := x
	x = 30
	_, _ = x, y
	sink(y)
}

func ctrl_int() {rt.P("fixture.go:20:6 ctrl_int")
	x := source()
	_ = fmt.Sprint(&x)
	y := x
	x = 30
	_, _ = x, y
	sink(x)
}

func flow_string() {rt.P("fixture.go:29:6 flow_string")
	x := sourceString()
	_ = fmt.Sprint(&x)
	y := x
	x = "c30"
	_, _ = x, y
	sinkString(y)
}

func ctrl_string() {rt.P("fixture.go:38:6 ctrl_string")
	x := sourceString()
	_ = fmt.Sprint(&x)
	y := x
	x = "c30"
	_, _ = x, y
	sinkString(x)
}

var flowVariants = map[string]func(){
	"flow_int": flow_int,
	"ctrl_int": ctrl_int,
	"flow_string": flow_string,
	"ctrl_string": ctrl_string,
}
