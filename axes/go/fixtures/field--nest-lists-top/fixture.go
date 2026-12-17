package main

import rt "github.com/yagihash/rivus-bench/harness/rt/go"

// field--nest-lists-top: for each type a flow function and its control, which differs from it in one line.

type gridInt struct {
	n    int
	rows [][]int
}

func flow_int() {rt.P("fixture.go:12:6 flow_int")
	g := gridInt{n: 20, rows: [][]int{{source(), 30}}}
	sink(g.rows[0][0])
}

func ctrl_int() {rt.P("fixture.go:17:6 ctrl_int")
	g := gridInt{n: 20, rows: [][]int{{source(), 30}}}
	sink(g.n)
}

type gridString struct {
	n    string
	rows [][]string
}

func flow_string() {rt.P("fixture.go:27:6 flow_string")
	g := gridString{n: "c20", rows: [][]string{{sourceString(), "c30"}}}
	sinkString(g.rows[0][0])
}

func ctrl_string() {rt.P("fixture.go:32:6 ctrl_string")
	g := gridString{n: "c20", rows: [][]string{{sourceString(), "c30"}}}
	sinkString(g.n)
}

var flowVariants = map[string]func(){
	"flow_int": flow_int,
	"ctrl_int": ctrl_int,
	"flow_string": flow_string,
	"ctrl_string": ctrl_string,
}
