package main

import (
	"bytes"
	"fmt"
	"io"

	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

// bystander--text: for each type a flow function and its control, which differs from it in one line.

type idleInt struct{}

func (idleInt) Read(p []byte) (int, error) {rt.P("fixture.go:15:16 idleInt.Read")
	return 0, nil
}

func (idleInt) Error() string {rt.P("fixture.go:19:16 idleInt.Error")
	return ""
}

func flow_int() {rt.P("fixture.go:23:6 flow_int")
	var b, c bytes.Buffer
	fmt.Fprint(&b, source())
	fmt.Fprint(&c, 20)
	data, _ := io.ReadAll(&b)
	var v int
	fmt.Sscan(string(data), &v)
	sink(v)
}

func ctrl_int() {rt.P("fixture.go:33:6 ctrl_int")
	var b, c bytes.Buffer
	fmt.Fprint(&b, source())
	fmt.Fprint(&c, 20)
	data, _ := io.ReadAll(&c)
	var v int
	fmt.Sscan(string(data), &v)
	sink(v)
}

type idleString struct{}

func (idleString) Read(p []byte) (int, error) {rt.P("fixture.go:45:19 idleString.Read")
	return 0, nil
}

func (idleString) Error() string {rt.P("fixture.go:49:19 idleString.Error")
	return ""
}

func flow_string() {rt.P("fixture.go:53:6 flow_string")
	var b, c bytes.Buffer
	fmt.Fprint(&b, sourceString())
	fmt.Fprint(&c, "c20")
	data, _ := io.ReadAll(&b)
	var v string
	fmt.Sscan(string(data), &v)
	sinkString(v)
}

func ctrl_string() {rt.P("fixture.go:63:6 ctrl_string")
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
