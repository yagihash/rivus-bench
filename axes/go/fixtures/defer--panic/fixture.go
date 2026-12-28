package main

import rt "github.com/yagihash/rivus-bench/harness/rt/go"

// defer--panic: for each type a flow function and its control, which differs from it in one line.

func flow_int() {rt.P("fixture.go:7:6 flow_int")
	defer func() {rt.P("fixture.go:8:8 func-lit")
		_ = recover()
	}()
	s, t := 20, 20
	_ = t
	defer func() {rt.P("fixture.go:13:8 func-lit")
		sink(s)
	}()
	s = source()
	t = 30
	panic("stop")
}

func ctrl_int() {rt.P("fixture.go:21:6 ctrl_int")
	defer func() {rt.P("fixture.go:22:8 func-lit")
		_ = recover()
	}()
	s, t := 20, 20
	_ = t
	defer func() {rt.P("fixture.go:27:8 func-lit")
		sink(s)
	}()
	s = source()
	s = 30
	panic("stop")
}

func flow_string() {rt.P("fixture.go:35:6 flow_string")
	defer func() {rt.P("fixture.go:36:8 func-lit")
		_ = recover()
	}()
	s, t := "c20", "c20"
	_ = t
	defer func() {rt.P("fixture.go:41:8 func-lit")
		sinkString(s)
	}()
	s = sourceString()
	t = "c30"
	panic("stop")
}

func ctrl_string() {rt.P("fixture.go:49:6 ctrl_string")
	defer func() {rt.P("fixture.go:50:8 func-lit")
		_ = recover()
	}()
	s, t := "c20", "c20"
	_ = t
	defer func() {rt.P("fixture.go:55:8 func-lit")
		sinkString(s)
	}()
	s = sourceString()
	s = "c30"
	panic("stop")
}

var flowVariants = map[string]func(){
	"flow_int": flow_int,
	"ctrl_int": ctrl_int,
	"flow_string": flow_string,
	"ctrl_string": ctrl_string,
}
