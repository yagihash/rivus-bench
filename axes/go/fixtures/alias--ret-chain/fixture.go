package main

import rt "github.com/yagihash/rivus-bench/harness/rt/go"

// alias--ret-chain: for each type a flow function and its control, which differs from it in one line.

type objInt struct{ val int }

func passInt(o *objInt) *objInt {rt.P("fixture.go:9:6 passInt")
	return o
}

func pass2Int(o *objInt) *objInt {rt.P("fixture.go:13:6 pass2Int")
	return passInt(o)
}

func dupInt(o *objInt) *objInt {rt.P("fixture.go:17:6 dupInt")
	c := *o
	return &c
}

func dup2Int(o *objInt) *objInt {rt.P("fixture.go:22:6 dup2Int")
	return dupInt(o)
}

func flow_int() {rt.P("fixture.go:26:6 flow_int")
	o := &objInt{val: 20}
	p := pass2Int(o)
	p.val = source()
	sink(o.val)
}

func ctrl_int() {rt.P("fixture.go:33:6 ctrl_int")
	o := &objInt{val: 20}
	p := dup2Int(o)
	p.val = source()
	sink(o.val)
}

type objString struct{ val string }

func passString(o *objString) *objString {rt.P("fixture.go:42:6 passString")
	return o
}

func pass2String(o *objString) *objString {rt.P("fixture.go:46:6 pass2String")
	return passString(o)
}

func dupString(o *objString) *objString {rt.P("fixture.go:50:6 dupString")
	c := *o
	return &c
}

func dup2String(o *objString) *objString {rt.P("fixture.go:55:6 dup2String")
	return dupString(o)
}

func flow_string() {rt.P("fixture.go:59:6 flow_string")
	o := &objString{val: "c20"}
	p := pass2String(o)
	p.val = sourceString()
	sinkString(o.val)
}

func ctrl_string() {rt.P("fixture.go:66:6 ctrl_string")
	o := &objString{val: "c20"}
	p := dup2String(o)
	p.val = sourceString()
	sinkString(o.val)
}

var flowVariants = map[string]func(){
	"flow_int": flow_int,
	"ctrl_int": ctrl_int,
	"flow_string": flow_string,
	"ctrl_string": ctrl_string,
}
