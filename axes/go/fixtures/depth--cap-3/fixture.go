package main

import rt "github.com/yagihash/rivus-bench/harness/rt/go"

// depth--cap-3: for each type a flow function and its control, which differs from it in one line.

func flow_int() {rt.P("fixture.go:7:6 flow_int")
	v := source()
	k := 20
	_, _ = v, k
	f := func() int {rt.P("fixture.go:11:7 func-lit")
		return v
	}
	g := func() int {rt.P("fixture.go:14:7 func-lit")
		return f()
	}
	var h func(n int) int
	h = func(n int) int {rt.P("fixture.go:18:6 func-lit")
		if n == 0 {
			return g()
		}
		return h(n - 1)
	}
	sink(h(1))
}

func ctrl_int() {rt.P("fixture.go:27:6 ctrl_int")
	v := source()
	k := 20
	_, _ = v, k
	f := func() int {rt.P("fixture.go:31:7 func-lit")
		return k
	}
	g := func() int {rt.P("fixture.go:34:7 func-lit")
		return f()
	}
	var h func(n int) int
	h = func(n int) int {rt.P("fixture.go:38:6 func-lit")
		if n == 0 {
			return g()
		}
		return h(n - 1)
	}
	sink(h(1))
}

func flow_string() {rt.P("fixture.go:47:6 flow_string")
	v := sourceString()
	k := "c20"
	_, _ = v, k
	f := func() string {rt.P("fixture.go:51:7 func-lit")
		return v
	}
	g := func() string {rt.P("fixture.go:54:7 func-lit")
		return f()
	}
	var h func(n int) string
	h = func(n int) string {rt.P("fixture.go:58:6 func-lit")
		if n == 0 {
			return g()
		}
		return h(n - 1)
	}
	sinkString(h(1))
}

func ctrl_string() {rt.P("fixture.go:67:6 ctrl_string")
	v := sourceString()
	k := "c20"
	_, _ = v, k
	f := func() string {rt.P("fixture.go:71:7 func-lit")
		return k
	}
	g := func() string {rt.P("fixture.go:74:7 func-lit")
		return f()
	}
	var h func(n int) string
	h = func(n int) string {rt.P("fixture.go:78:6 func-lit")
		if n == 0 {
			return g()
		}
		return h(n - 1)
	}
	sinkString(h(1))
}

var flowVariants = map[string]func(){
	"flow_int": flow_int,
	"ctrl_int": ctrl_int,
	"flow_string": flow_string,
	"ctrl_string": ctrl_string,
}
