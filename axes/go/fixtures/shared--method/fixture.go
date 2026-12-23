package main

import rt "github.com/yagihash/rivus-bench/harness/rt/go"

// shared--method: for each type a flow function and its control, which differs from it in one line.

type regInt struct{ v int }

func (r *regInt) set(v int) {rt.P("fixture.go:9:18 regInt.set")
	r.v = v
}

func (r *regInt) get() int {rt.P("fixture.go:13:18 regInt.get")
	return r.v
}

var sharedIntReg = &regInt{v: 20}

func sharedInt() *regInt {rt.P("fixture.go:19:6 sharedInt")
	return sharedIntReg
}

func freshInt() *regInt {rt.P("fixture.go:23:6 freshInt")
	return &regInt{v: 30}
}

func flow_int() {rt.P("fixture.go:27:6 flow_int")
	sharedInt().set(source())
	sink(sharedInt().get())
}

func ctrl_int() {rt.P("fixture.go:32:6 ctrl_int")
	sharedInt().set(source())
	sink(freshInt().get())
}

type regString struct{ v string }

func (r *regString) set(v string) {rt.P("fixture.go:39:21 regString.set")
	r.v = v
}

func (r *regString) get() string {rt.P("fixture.go:43:21 regString.get")
	return r.v
}

var sharedStringReg = &regString{v: "c20"}

func sharedString() *regString {rt.P("fixture.go:49:6 sharedString")
	return sharedStringReg
}

func freshString() *regString {rt.P("fixture.go:53:6 freshString")
	return &regString{v: "c30"}
}

func flow_string() {rt.P("fixture.go:57:6 flow_string")
	sharedString().set(sourceString())
	sinkString(sharedString().get())
}

func ctrl_string() {rt.P("fixture.go:62:6 ctrl_string")
	sharedString().set(sourceString())
	sinkString(freshString().get())
}

var flowVariants = map[string]func(){
	"flow_int": flow_int,
	"ctrl_int": ctrl_int,
	"flow_string": flow_string,
	"ctrl_string": ctrl_string,
}
