package main

import rt "github.com/yagihash/rivus-bench/harness/rt/go"

// closure--chain-local-3: for each type a flow function and its control, which differs from it in one line.

func flow_int() {rt.P("fixture.go:7:6 flow_int")
	v, k, u := source(), 20, 30
	_, _, _ = v, k, u
	fin := func() int {rt.P("fixture.go:10:9 func-lit")
		return v
	}
	g := func() int {rt.P("fixture.go:13:7 func-lit")
		return u
	}
	f1 := fin
	fin = func() int {rt.P("fixture.go:17:8 func-lit")
		g()
		return f1()
	}
	f2 := fin
	fin = func() int {rt.P("fixture.go:22:8 func-lit")
		g()
		return f2()
	}
	sink(fin())
}

func ctrl_int() {rt.P("fixture.go:29:6 ctrl_int")
	v, k, u := source(), 20, 30
	_, _, _ = v, k, u
	fin := func() int {rt.P("fixture.go:32:9 func-lit")
		return k
	}
	g := func() int {rt.P("fixture.go:35:7 func-lit")
		return u
	}
	f1 := fin
	fin = func() int {rt.P("fixture.go:39:8 func-lit")
		g()
		return f1()
	}
	f2 := fin
	fin = func() int {rt.P("fixture.go:44:8 func-lit")
		g()
		return f2()
	}
	sink(fin())
}

func flow_string() {rt.P("fixture.go:51:6 flow_string")
	v, k, u := sourceString(), "c20", "c30"
	_, _, _ = v, k, u
	fin := func() string {rt.P("fixture.go:54:9 func-lit")
		return v
	}
	g := func() string {rt.P("fixture.go:57:7 func-lit")
		return u
	}
	f1 := fin
	fin = func() string {rt.P("fixture.go:61:8 func-lit")
		g()
		return f1()
	}
	f2 := fin
	fin = func() string {rt.P("fixture.go:66:8 func-lit")
		g()
		return f2()
	}
	sinkString(fin())
}

func ctrl_string() {rt.P("fixture.go:73:6 ctrl_string")
	v, k, u := sourceString(), "c20", "c30"
	_, _, _ = v, k, u
	fin := func() string {rt.P("fixture.go:76:9 func-lit")
		return k
	}
	g := func() string {rt.P("fixture.go:79:7 func-lit")
		return u
	}
	f1 := fin
	fin = func() string {rt.P("fixture.go:83:8 func-lit")
		g()
		return f1()
	}
	f2 := fin
	fin = func() string {rt.P("fixture.go:88:8 func-lit")
		g()
		return f2()
	}
	sinkString(fin())
}

var flowVariants = map[string]func(){
	"flow_int": flow_int,
	"ctrl_int": ctrl_int,
	"flow_string": flow_string,
	"ctrl_string": ctrl_string,
}
