package main

import rt "github.com/yagihash/rivus-bench/harness/rt/go"

// closure--pair-struct: for each type a flow function and its control, which differs from it in one line.

type pairInt struct {
	set func(int)
	get func() int
}

func mkInt() pairInt {rt.P("fixture.go:12:6 mkInt")
	var v int
	set := func(x int) {rt.P("fixture.go:14:9 func-lit")
		v = x
	}
	get := func() int {rt.P("fixture.go:17:9 func-lit")
		return v
	}
	return pairInt{set: set, get: get}
}

func flow_int() {rt.P("fixture.go:23:6 flow_int")
	a := mkInt()
	b := mkInt()
	_, _ = a, b
	a.set(source())
	b.set(20)
	sink(a.get())
}

func ctrl_int() {rt.P("fixture.go:32:6 ctrl_int")
	a := mkInt()
	b := mkInt()
	_, _ = a, b
	a.set(source())
	b.set(20)
	sink(b.get())
}

type pairString struct {
	set func(string)
	get func() string
}

func mkString() pairString {rt.P("fixture.go:46:6 mkString")
	var v string
	set := func(x string) {rt.P("fixture.go:48:9 func-lit")
		v = x
	}
	get := func() string {rt.P("fixture.go:51:9 func-lit")
		return v
	}
	return pairString{set: set, get: get}
}

func flow_string() {rt.P("fixture.go:57:6 flow_string")
	a := mkString()
	b := mkString()
	_, _ = a, b
	a.set(sourceString())
	b.set("c20")
	sinkString(a.get())
}

func ctrl_string() {rt.P("fixture.go:66:6 ctrl_string")
	a := mkString()
	b := mkString()
	_, _ = a, b
	a.set(sourceString())
	b.set("c20")
	sinkString(b.get())
}

var flowVariants = map[string]func(){
	"flow_int": flow_int,
	"ctrl_int": ctrl_int,
	"flow_string": flow_string,
	"ctrl_string": ctrl_string,
}
