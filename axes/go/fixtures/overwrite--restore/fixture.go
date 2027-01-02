package main

import rt "github.com/yagihash/rivus-bench/harness/rt/go"

// overwrite--restore: for each type a flow function and two controls, each of which differs from it in one line.

func fInt(p *int) {rt.P("fixture.go:7:6 fInt")
	old := *p
	*p = 30
	*p = old
}

func gInt(p *int) {rt.P("fixture.go:13:6 gInt")
	old := *p
	*p = old
	*p = 30
}

func flow_int() {rt.P("fixture.go:19:6 flow_int")
	s, k := source(), 20
	_, _ = s, k
	x := s
	fInt(&x)
	sink(x)
}

func ctrl_int() {rt.P("fixture.go:27:6 ctrl_int")
	s, k := source(), 20
	_, _ = s, k
	x := s
	gInt(&x)
	sink(x)
}

func ctrl2_int() {rt.P("fixture.go:35:6 ctrl2_int")
	s, k := source(), 20
	_, _ = s, k
	x := k
	fInt(&x)
	sink(x)
}

func fString(p *string) {rt.P("fixture.go:43:6 fString")
	old := *p
	*p = "c30"
	*p = old
}

func gString(p *string) {rt.P("fixture.go:49:6 gString")
	old := *p
	*p = old
	*p = "c30"
}

func flow_string() {rt.P("fixture.go:55:6 flow_string")
	s, k := sourceString(), "c20"
	_, _ = s, k
	x := s
	fString(&x)
	sinkString(x)
}

func ctrl_string() {rt.P("fixture.go:63:6 ctrl_string")
	s, k := sourceString(), "c20"
	_, _ = s, k
	x := s
	gString(&x)
	sinkString(x)
}

func ctrl2_string() {rt.P("fixture.go:71:6 ctrl2_string")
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
