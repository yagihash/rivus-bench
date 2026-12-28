package main

import rt "github.com/yagihash/rivus-bench/harness/rt/go"

// defer--order: for each type a flow function and its control, which differs from it in one line.

func flow_int() {rt.P("fixture.go:7:6 flow_int")
	a := source()
	x, y := 20, a
	s := 30
	defer func() {rt.P("fixture.go:11:8 func-lit")
		s = x
	}()
	defer func() {rt.P("fixture.go:14:8 func-lit")
		sink(s)
	}()
	defer func() {rt.P("fixture.go:17:8 func-lit")
		s = y
	}()
}

func ctrl_int() {rt.P("fixture.go:22:6 ctrl_int")
	a := source()
	x, y := a, 20
	s := 30
	defer func() {rt.P("fixture.go:26:8 func-lit")
		s = x
	}()
	defer func() {rt.P("fixture.go:29:8 func-lit")
		sink(s)
	}()
	defer func() {rt.P("fixture.go:32:8 func-lit")
		s = y
	}()
}

func flow_string() {rt.P("fixture.go:37:6 flow_string")
	a := sourceString()
	x, y := "c20", a
	s := "c30"
	defer func() {rt.P("fixture.go:41:8 func-lit")
		s = x
	}()
	defer func() {rt.P("fixture.go:44:8 func-lit")
		sinkString(s)
	}()
	defer func() {rt.P("fixture.go:47:8 func-lit")
		s = y
	}()
}

func ctrl_string() {rt.P("fixture.go:52:6 ctrl_string")
	a := sourceString()
	x, y := a, "c20"
	s := "c30"
	defer func() {rt.P("fixture.go:56:8 func-lit")
		s = x
	}()
	defer func() {rt.P("fixture.go:59:8 func-lit")
		sinkString(s)
	}()
	defer func() {rt.P("fixture.go:62:8 func-lit")
		s = y
	}()
}

var flowVariants = map[string]func(){
	"flow_int": flow_int,
	"ctrl_int": ctrl_int,
	"flow_string": flow_string,
	"ctrl_string": ctrl_string,
}
