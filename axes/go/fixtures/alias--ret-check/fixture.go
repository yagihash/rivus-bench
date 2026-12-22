package main

import rt "github.com/yagihash/rivus-bench/harness/rt/go"

// alias--ret-check: for each type a flow function and its control, which differs from it in one line.

type objInt struct{ val int }

func passInt(o *objInt) *objInt {rt.P("fixture.go:9:6 passInt")
	return o
}

func dupInt(o *objInt) *objInt {rt.P("fixture.go:13:6 dupInt")
	c := *o
	return &c
}

func checkInt(o *objInt) {rt.P("fixture.go:18:6 checkInt")
	sink(o.val)
}

func flow_int() {rt.P("fixture.go:22:6 flow_int")
	o := &objInt{val: 20}
	p := passInt(o)
	p.val = source()
	checkInt(o)
}

func ctrl_int() {rt.P("fixture.go:29:6 ctrl_int")
	o := &objInt{val: 20}
	p := dupInt(o)
	p.val = source()
	checkInt(o)
}

type objString struct{ val string }

func passString(o *objString) *objString {rt.P("fixture.go:38:6 passString")
	return o
}

func dupString(o *objString) *objString {rt.P("fixture.go:42:6 dupString")
	c := *o
	return &c
}

func checkString(o *objString) {rt.P("fixture.go:47:6 checkString")
	sinkString(o.val)
}

func flow_string() {rt.P("fixture.go:51:6 flow_string")
	o := &objString{val: "c20"}
	p := passString(o)
	p.val = sourceString()
	checkString(o)
}

func ctrl_string() {rt.P("fixture.go:58:6 ctrl_string")
	o := &objString{val: "c20"}
	p := dupString(o)
	p.val = sourceString()
	checkString(o)
}

var flowVariants = map[string]func(){
	"flow_int": flow_int,
	"ctrl_int": ctrl_int,
	"flow_string": flow_string,
	"ctrl_string": ctrl_string,
}
