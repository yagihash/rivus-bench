package main

import rt "github.com/yagihash/rivus-bench/harness/rt/go"

// depth--rd-3: for each type a flow function and its control, which differs from it in one line.

type fileInt struct{ id, other int }

type fsInt struct{ files []fileInt }

func flow_int() {rt.P("fixture.go:11:6 flow_int")
	v := source()
	f := fsInt{files: []fileInt{{id: v, other: 20}}}
	sink(f.files[0].id)
}

func ctrl_int() {rt.P("fixture.go:17:6 ctrl_int")
	v := source()
	f := fsInt{files: []fileInt{{id: v, other: 20}}}
	sink(f.files[0].other)
}

type fileString struct{ id, other string }

type fsString struct{ files []fileString }

func flow_string() {rt.P("fixture.go:27:6 flow_string")
	v := sourceString()
	f := fsString{files: []fileString{{id: v, other: "c20"}}}
	sinkString(f.files[0].id)
}

func ctrl_string() {rt.P("fixture.go:33:6 ctrl_string")
	v := sourceString()
	f := fsString{files: []fileString{{id: v, other: "c20"}}}
	sinkString(f.files[0].other)
}

var flowVariants = map[string]func(){
	"flow_int": flow_int,
	"ctrl_int": ctrl_int,
	"flow_string": flow_string,
	"ctrl_string": ctrl_string,
}
