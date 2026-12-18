package main

import (
	"fmt"

	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

// overwrite--len-cond: for each type a flow function and its control, which differs from it in one line.

func sizeInt(p *int) int {rt.P("fixture.go:11:6 sizeInt")
	return len(fmt.Sprint(*p))
}

func flow_int() {rt.P("fixture.go:15:6 flow_int")
	x := source()
	_ = sizeInt(&x)
	k := 0
	if k > 0 {
		x = 30
	}
	sink(x)
}

func ctrl_int() {rt.P("fixture.go:25:6 ctrl_int")
	x := source()
	_ = sizeInt(&x)
	k := 1
	if k > 0 {
		x = 30
	}
	sink(x)
}

func sizeString(p *string) int {rt.P("fixture.go:35:6 sizeString")
	return len(fmt.Sprint(*p))
}

func flow_string() {rt.P("fixture.go:39:6 flow_string")
	x := sourceString()
	_ = sizeString(&x)
	k := 0
	if k > 0 {
		x = "c30"
	}
	sinkString(x)
}

func ctrl_string() {rt.P("fixture.go:49:6 ctrl_string")
	x := sourceString()
	_ = sizeString(&x)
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
