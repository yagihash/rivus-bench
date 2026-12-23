package main

import rt "github.com/yagihash/rivus-bench/harness/rt/go"

// shared--func: for each type a flow function and its control, which differs from it in one line.

type regInt struct{ a, b int }

var regIntVar = regInt{a: 20, b: 30}

func storeInt(v int) {rt.P("fixture.go:11:6 storeInt")
	regIntVar.a = v
}

func loadAInt() int {rt.P("fixture.go:15:6 loadAInt")
	return regIntVar.a
}

func loadBInt() int {rt.P("fixture.go:19:6 loadBInt")
	return regIntVar.b
}

func flow_int() {rt.P("fixture.go:23:6 flow_int")
	storeInt(source())
	sink(loadAInt())
}

func ctrl_int() {rt.P("fixture.go:28:6 ctrl_int")
	storeInt(source())
	sink(loadBInt())
}

type regString struct{ a, b string }

var regStringVar = regString{a: "c20", b: "c30"}

func storeString(v string) {rt.P("fixture.go:37:6 storeString")
	regStringVar.a = v
}

func loadAString() string {rt.P("fixture.go:41:6 loadAString")
	return regStringVar.a
}

func loadBString() string {rt.P("fixture.go:45:6 loadBString")
	return regStringVar.b
}

func flow_string() {rt.P("fixture.go:49:6 flow_string")
	storeString(sourceString())
	sinkString(loadAString())
}

func ctrl_string() {rt.P("fixture.go:54:6 ctrl_string")
	storeString(sourceString())
	sinkString(loadBString())
}

var flowVariants = map[string]func(){
	"flow_int": flow_int,
	"ctrl_int": ctrl_int,
	"flow_string": flow_string,
	"ctrl_string": ctrl_string,
}
