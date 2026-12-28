package main

import rt "github.com/yagihash/rivus-bench/harness/rt/go"

// defer--map-store: for each type a flow function and its control, which differs from it in one line.

func flow_int() {rt.P("fixture.go:7:6 flow_int")
	m := map[string]int{"a": 20, "b": 20}
	defer func() {rt.P("fixture.go:9:8 func-lit")
		sink(m["a"])
	}()
	m["a"] = source()
}

func ctrl_int() {rt.P("fixture.go:15:6 ctrl_int")
	m := map[string]int{"a": 20, "b": 20}
	defer func() {rt.P("fixture.go:17:8 func-lit")
		sink(m["a"])
	}()
	m["b"] = source()
}

func flow_string() {rt.P("fixture.go:23:6 flow_string")
	m := map[string]string{"a": "c20", "b": "c20"}
	defer func() {rt.P("fixture.go:25:8 func-lit")
		sinkString(m["a"])
	}()
	m["a"] = sourceString()
}

func ctrl_string() {rt.P("fixture.go:31:6 ctrl_string")
	m := map[string]string{"a": "c20", "b": "c20"}
	defer func() {rt.P("fixture.go:33:8 func-lit")
		sinkString(m["a"])
	}()
	m["b"] = sourceString()
}

var flowVariants = map[string]func(){
	"flow_int": flow_int,
	"ctrl_int": ctrl_int,
	"flow_string": flow_string,
	"ctrl_string": ctrl_string,
}
