package main

import rt "github.com/yagihash/rivus-bench/harness/rt/go"

// defer--loop: for each type a flow function and its control, which differs from it in one line.

func flow_int() {rt.P("fixture.go:7:6 flow_int")
	for i := 0; i < 2; i++ {
		s, t := 20, 20
		_ = t
		defer func() {rt.P("fixture.go:11:9 func-lit")
			sink(s)
		}()
		s = source()
		t = 30
	}
}

func ctrl_int() {rt.P("fixture.go:19:6 ctrl_int")
	for i := 0; i < 2; i++ {
		s, t := 20, 20
		_ = t
		defer func() {rt.P("fixture.go:23:9 func-lit")
			sink(s)
		}()
		s = source()
		s = 30
	}
}

func flow_string() {rt.P("fixture.go:31:6 flow_string")
	for i := 0; i < 2; i++ {
		s, t := "c20", "c20"
		_ = t
		defer func() {rt.P("fixture.go:35:9 func-lit")
			sinkString(s)
		}()
		s = sourceString()
		t = "c30"
	}
}

func ctrl_string() {rt.P("fixture.go:43:6 ctrl_string")
	for i := 0; i < 2; i++ {
		s, t := "c20", "c20"
		_ = t
		defer func() {rt.P("fixture.go:47:9 func-lit")
			sinkString(s)
		}()
		s = sourceString()
		s = "c30"
	}
}

var flowVariants = map[string]func(){
	"flow_int": flow_int,
	"ctrl_int": ctrl_int,
	"flow_string": flow_string,
	"ctrl_string": ctrl_string,
}
