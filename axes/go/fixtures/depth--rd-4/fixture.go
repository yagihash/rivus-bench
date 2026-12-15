package main

import rt "github.com/yagihash/rivus-bench/harness/rt/go"

// depth--rd-4: for each type a flow function and its control, which differs from it in one line.

type contentInt struct{ id, other int }

type fileInt struct{ content contentInt }

type fsInt struct{ files []fileInt }

func flow_int() {rt.P("fixture.go:13:6 flow_int")
	v := source()
	f := fsInt{files: []fileInt{{content: contentInt{id: v, other: 20}}}}
	sink(f.files[0].content.id)
}

func ctrl_int() {rt.P("fixture.go:19:6 ctrl_int")
	v := source()
	f := fsInt{files: []fileInt{{content: contentInt{id: v, other: 20}}}}
	sink(f.files[0].content.other)
}

type contentString struct{ id, other string }

type fileString struct{ content contentString }

type fsString struct{ files []fileString }

func flow_string() {rt.P("fixture.go:31:6 flow_string")
	v := sourceString()
	f := fsString{files: []fileString{{content: contentString{id: v, other: "c20"}}}}
	sinkString(f.files[0].content.id)
}

func ctrl_string() {rt.P("fixture.go:37:6 ctrl_string")
	v := sourceString()
	f := fsString{files: []fileString{{content: contentString{id: v, other: "c20"}}}}
	sinkString(f.files[0].content.other)
}

var flowVariants = map[string]func(){
	"flow_int": flow_int,
	"ctrl_int": ctrl_int,
	"flow_string": flow_string,
	"ctrl_string": ctrl_string,
}
