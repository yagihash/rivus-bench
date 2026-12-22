package main

import rt "github.com/yagihash/rivus-bench/harness/rt/go"

// alias--new-loop: for each type a flow function and its control, which differs from it in one line.

type objInt struct{ val int }

func fillInt() (xs, ys []*objInt) {rt.P("fixture.go:9:6 fillInt")
	for i := 0; i < 2; i++ {
		o := &objInt{val: 20}
		xs = append(xs, o)
		ys = append(ys, o)
	}
	return xs, ys
}

func flow_int() {rt.P("fixture.go:18:6 flow_int")
	xs, ys := fillInt()
	xs[0].val = source()
	sink(ys[0].val)
}

func ctrl_int() {rt.P("fixture.go:24:6 ctrl_int")
	xs, ys := fillInt()
	xs[0].val = source()
	sink(ys[1].val)
}

type objString struct{ val string }

func fillString() (xs, ys []*objString) {rt.P("fixture.go:32:6 fillString")
	for i := 0; i < 2; i++ {
		o := &objString{val: "c20"}
		xs = append(xs, o)
		ys = append(ys, o)
	}
	return xs, ys
}

func flow_string() {rt.P("fixture.go:41:6 flow_string")
	xs, ys := fillString()
	xs[0].val = sourceString()
	sinkString(ys[0].val)
}

func ctrl_string() {rt.P("fixture.go:47:6 ctrl_string")
	xs, ys := fillString()
	xs[0].val = sourceString()
	sinkString(ys[1].val)
}

var flowVariants = map[string]func(){
	"flow_int": flow_int,
	"ctrl_int": ctrl_int,
	"flow_string": flow_string,
	"ctrl_string": ctrl_string,
}
