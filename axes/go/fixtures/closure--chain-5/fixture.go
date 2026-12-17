package main

import rt "github.com/yagihash/rivus-bench/harness/rt/go"

// closure--chain-5: for each type a flow function and its control, which differs from it in one line.

type finInt struct{ f func() int }

func flow_int() {rt.P("fixture.go:9:6 flow_int")
	v, k, u := source(), 20, 30
	_, _, _ = v, k, u
	s := &finInt{f: func() int {rt.P("fixture.go:12:18 func-lit")
		return v
	}}
	g := func() int {rt.P("fixture.go:15:7 func-lit")
		return u
	}
	f1 := s.f
	s.f = func() int {rt.P("fixture.go:19:8 func-lit")
		g()
		return f1()
	}
	f2 := s.f
	s.f = func() int {rt.P("fixture.go:24:8 func-lit")
		g()
		return f2()
	}
	f3 := s.f
	s.f = func() int {rt.P("fixture.go:29:8 func-lit")
		g()
		return f3()
	}
	f4 := s.f
	s.f = func() int {rt.P("fixture.go:34:8 func-lit")
		g()
		return f4()
	}
	sink(s.f())
}

func ctrl_int() {rt.P("fixture.go:41:6 ctrl_int")
	v, k, u := source(), 20, 30
	_, _, _ = v, k, u
	s := &finInt{f: func() int {rt.P("fixture.go:44:18 func-lit")
		return k
	}}
	g := func() int {rt.P("fixture.go:47:7 func-lit")
		return u
	}
	f1 := s.f
	s.f = func() int {rt.P("fixture.go:51:8 func-lit")
		g()
		return f1()
	}
	f2 := s.f
	s.f = func() int {rt.P("fixture.go:56:8 func-lit")
		g()
		return f2()
	}
	f3 := s.f
	s.f = func() int {rt.P("fixture.go:61:8 func-lit")
		g()
		return f3()
	}
	f4 := s.f
	s.f = func() int {rt.P("fixture.go:66:8 func-lit")
		g()
		return f4()
	}
	sink(s.f())
}

type finString struct{ f func() string }

func flow_string() {rt.P("fixture.go:75:6 flow_string")
	v, k, u := sourceString(), "c20", "c30"
	_, _, _ = v, k, u
	s := &finString{f: func() string {rt.P("fixture.go:78:21 func-lit")
		return v
	}}
	g := func() string {rt.P("fixture.go:81:7 func-lit")
		return u
	}
	f1 := s.f
	s.f = func() string {rt.P("fixture.go:85:8 func-lit")
		g()
		return f1()
	}
	f2 := s.f
	s.f = func() string {rt.P("fixture.go:90:8 func-lit")
		g()
		return f2()
	}
	f3 := s.f
	s.f = func() string {rt.P("fixture.go:95:8 func-lit")
		g()
		return f3()
	}
	f4 := s.f
	s.f = func() string {rt.P("fixture.go:100:8 func-lit")
		g()
		return f4()
	}
	sinkString(s.f())
}

func ctrl_string() {rt.P("fixture.go:107:6 ctrl_string")
	v, k, u := sourceString(), "c20", "c30"
	_, _, _ = v, k, u
	s := &finString{f: func() string {rt.P("fixture.go:110:21 func-lit")
		return k
	}}
	g := func() string {rt.P("fixture.go:113:7 func-lit")
		return u
	}
	f1 := s.f
	s.f = func() string {rt.P("fixture.go:117:8 func-lit")
		g()
		return f1()
	}
	f2 := s.f
	s.f = func() string {rt.P("fixture.go:122:8 func-lit")
		g()
		return f2()
	}
	f3 := s.f
	s.f = func() string {rt.P("fixture.go:127:8 func-lit")
		g()
		return f3()
	}
	f4 := s.f
	s.f = func() string {rt.P("fixture.go:132:8 func-lit")
		g()
		return f4()
	}
	sinkString(s.f())
}

var flowVariants = map[string]func(){
	"flow_int": flow_int,
	"ctrl_int": ctrl_int,
	"flow_string": flow_string,
	"ctrl_string": ctrl_string,
}
