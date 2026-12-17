package main

import rt "github.com/yagihash/rivus-bench/harness/rt/go"

// closure--chain-fn-3: for each type a flow function and its control, which differs from it in one line.

type finInt struct{ f func() int }

func chainInt(s *finInt, g func() int) {rt.P("fixture.go:9:6 chainInt")
	f := s.f
	s.f = func() int {rt.P("fixture.go:11:8 func-lit")
		g()
		return f()
	}
}

func flow_int() {rt.P("fixture.go:17:6 flow_int")
	v, k, u := source(), 20, 30
	_, _, _ = v, k, u
	s := &finInt{f: func() int {rt.P("fixture.go:20:18 func-lit")
		return v
	}}
	g := func() int {rt.P("fixture.go:23:7 func-lit")
		return u
	}
	chainInt(s, g)
	chainInt(s, g)
	sink(s.f())
}

func ctrl_int() {rt.P("fixture.go:31:6 ctrl_int")
	v, k, u := source(), 20, 30
	_, _, _ = v, k, u
	s := &finInt{f: func() int {rt.P("fixture.go:34:18 func-lit")
		return k
	}}
	g := func() int {rt.P("fixture.go:37:7 func-lit")
		return u
	}
	chainInt(s, g)
	chainInt(s, g)
	sink(s.f())
}

type finString struct{ f func() string }

func chainString(s *finString, g func() string) {rt.P("fixture.go:47:6 chainString")
	f := s.f
	s.f = func() string {rt.P("fixture.go:49:8 func-lit")
		g()
		return f()
	}
}

func flow_string() {rt.P("fixture.go:55:6 flow_string")
	v, k, u := sourceString(), "c20", "c30"
	_, _, _ = v, k, u
	s := &finString{f: func() string {rt.P("fixture.go:58:21 func-lit")
		return v
	}}
	g := func() string {rt.P("fixture.go:61:7 func-lit")
		return u
	}
	chainString(s, g)
	chainString(s, g)
	sinkString(s.f())
}

func ctrl_string() {rt.P("fixture.go:69:6 ctrl_string")
	v, k, u := sourceString(), "c20", "c30"
	_, _, _ = v, k, u
	s := &finString{f: func() string {rt.P("fixture.go:72:21 func-lit")
		return k
	}}
	g := func() string {rt.P("fixture.go:75:7 func-lit")
		return u
	}
	chainString(s, g)
	chainString(s, g)
	sinkString(s.f())
}

var flowVariants = map[string]func(){
	"flow_int": flow_int,
	"ctrl_int": ctrl_int,
	"flow_string": flow_string,
	"ctrl_string": ctrl_string,
}
