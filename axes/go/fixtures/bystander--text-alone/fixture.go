package main

import (
	"bytes"
	"fmt"
	"io"

	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

// bystander--text-alone: for each type a flow function and its control, which differs from it in one line.

func flow_int() {rt.P("fixture.go:13:6 flow_int")
	var b, c bytes.Buffer
	fmt.Fprint(&b, source())
	fmt.Fprint(&c, 20)
	data, _ := io.ReadAll(&b)
	var v int
	fmt.Sscan(string(data), &v)
	sink(v)
}

func ctrl_int() {rt.P("fixture.go:23:6 ctrl_int")
	var b, c bytes.Buffer
	fmt.Fprint(&b, source())
	fmt.Fprint(&c, 20)
	data, _ := io.ReadAll(&c)
	var v int
	fmt.Sscan(string(data), &v)
	sink(v)
}

func flow_string() {rt.P("fixture.go:33:6 flow_string")
	var b, c bytes.Buffer
	fmt.Fprint(&b, sourceString())
	fmt.Fprint(&c, "c20")
	data, _ := io.ReadAll(&b)
	var v string
	fmt.Sscan(string(data), &v)
	sinkString(v)
}

func ctrl_string() {rt.P("fixture.go:43:6 ctrl_string")
	var b, c bytes.Buffer
	fmt.Fprint(&b, sourceString())
	fmt.Fprint(&c, "c20")
	data, _ := io.ReadAll(&c)
	var v string
	fmt.Sscan(string(data), &v)
	sinkString(v)
}

var flowVariants = map[string]func(){
	"flow_int": flow_int,
	"ctrl_int": ctrl_int,
	"flow_string": flow_string,
	"ctrl_string": ctrl_string,
}
