package main

import rt "github.com/yagihash/rivus-bench/harness/rt/go"

// overwrite--restore-self: for each type a flow function and two controls, each of which differs from it in one line.

func fInt(p *int) {rt.P("fixture.go:7:6 fInt")
	old := *p
	*p = old
}

func gInt(p *int) {rt.P("fixture.go:12:6 gInt")
	old := *p
	*p = old
	*p = 30
}

func flow_int() {rt.P("fixture.go:18:6 flow_int")
	s, k := source(), 20
	_, _ = s, k
	x := s
	fInt(&x)
	sink(x)
}

func ctrl_int() {rt.P("fixture.go:26:6 ctrl_int")
	s, k := source(), 20
	_, _ = s, k
	x := s
	gInt(&x)
	sink(x)
}

func ctrl2_int() {rt.P("fixture.go:34:6 ctrl2_int")
	s, k := source(), 20
	_, _ = s, k
	x := k
	fInt(&x)
	sink(x)
}

func fString(p *string) {rt.P("fixture.go:42:6 fString")
	old := *p
	*p = old
}

func gString(p *string) {rt.P("fixture.go:47:6 gString")
	old := *p
	*p = old
	*p = "c30"
}

func flow_string() {rt.P("fixture.go:53:6 flow_string")
	s, k := sourceString(), "c20"
	_, _ = s, k
	x := s
	fString(&x)
	sinkString(x)
}

func ctrl_string() {rt.P("fixture.go:61:6 ctrl_string")
	s, k := sourceString(), "c20"
	_, _ = s, k
	x := s
	gString(&x)
	sinkString(x)
}

func ctrl2_string() {rt.P("fixture.go:69:6 ctrl2_string")
	s, k := sourceString(), "c20"
	_, _ = s, k
	x := k
	fString(&x)
	sinkString(x)
}

var flowVariants = map[string]func(){
	"flow_int": flow_int,
	"ctrl_int": ctrl_int,
	"ctrl2_int": ctrl2_int,
	"flow_string": flow_string,
	"ctrl_string": ctrl_string,
	"ctrl2_string": ctrl2_string,
}
