package main

import rt "github.com/yagihash/rivus-bench/harness/rt/go"

// defer--named-result: for each type a flow function and its control, which differs from it in one line.

func flow_int() {rt.P("fixture.go:7:6 flow_int")
	run := func() (r int) {rt.P("fixture.go:8:9 func-lit")
		s := 20
		defer func(v int) {rt.P("fixture.go:10:9 func-lit")
			r = s
		}(s)
		s = source()
		return 30
	}
	sink(run())
}

func ctrl_int() {rt.P("fixture.go:19:6 ctrl_int")
	run := func() (r int) {rt.P("fixture.go:20:9 func-lit")
		s := 20
		defer func(v int) {rt.P("fixture.go:22:9 func-lit")
			r = v
		}(s)
		s = source()
		return 30
	}
	sink(run())
}

func flow_string() {rt.P("fixture.go:31:6 flow_string")
	run := func() (r string) {rt.P("fixture.go:32:9 func-lit")
		s := "c20"
		defer func(v string) {rt.P("fixture.go:34:9 func-lit")
			r = s
		}(s)
		s = sourceString()
		return "c30"
	}
	sinkString(run())
}

func ctrl_string() {rt.P("fixture.go:43:6 ctrl_string")
	run := func() (r string) {rt.P("fixture.go:44:9 func-lit")
		s := "c20"
		defer func(v string) {rt.P("fixture.go:46:9 func-lit")
			r = v
		}(s)
		s = sourceString()
		return "c30"
	}
	sinkString(run())
}

var flowVariants = map[string]func(){
	"flow_int": flow_int,
	"ctrl_int": ctrl_int,
	"flow_string": flow_string,
	"ctrl_string": ctrl_string,
}
