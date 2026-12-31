package main

import rt "github.com/yagihash/rivus-bench/harness/rt/go"

// origin--type-narrow-2: for each type a flow function and two controls, each of which differs from it in one line.

type objInt struct{ val int }

func (o *objInt) name() string {rt.P("fixture.go:9:18 objInt.name")
	return "o"
}

type namedInt interface{ name() string }

func setInt[E any](x E, v int) {rt.P("fixture.go:15:6 setInt")
	if n, ok := any(x).(namedInt); ok {
		if o, ok := n.(*objInt); ok {
			o.val = v
		}
	}
}

func flow_int() {rt.P("fixture.go:23:6 flow_int")
	o := &objInt{val: 30}
	o2 := &objInt{val: 30}
	s, k := source(), 20
	_, _, _ = o2, s, k
	setInt(o, s)
	sink(o.val)
}

func ctrl_int() {rt.P("fixture.go:32:6 ctrl_int")
	o := &objInt{val: 30}
	o2 := &objInt{val: 30}
	s, k := source(), 20
	_, _, _ = o2, s, k
	setInt(o, s)
	sink(o2.val)
}

func ctrl2_int() {rt.P("fixture.go:41:6 ctrl2_int")
	o := &objInt{val: 30}
	o2 := &objInt{val: 30}
	s, k := source(), 20
	_, _, _ = o2, s, k
	setInt(o, k)
	sink(o.val)
}

type objString struct{ val string }

func (o *objString) name() string {rt.P("fixture.go:52:21 objString.name")
	return "o"
}

type namedString interface{ name() string }

func setString[E any](x E, v string) {rt.P("fixture.go:58:6 setString")
	if n, ok := any(x).(namedString); ok {
		if o, ok := n.(*objString); ok {
			o.val = v
		}
	}
}

func flow_string() {rt.P("fixture.go:66:6 flow_string")
	o := &objString{val: "c30"}
	o2 := &objString{val: "c30"}
	s, k := sourceString(), "c20"
	_, _, _ = o2, s, k
	setString(o, s)
	sinkString(o.val)
}

func ctrl_string() {rt.P("fixture.go:75:6 ctrl_string")
	o := &objString{val: "c30"}
	o2 := &objString{val: "c30"}
	s, k := sourceString(), "c20"
	_, _, _ = o2, s, k
	setString(o, s)
	sinkString(o2.val)
}

func ctrl2_string() {rt.P("fixture.go:84:6 ctrl2_string")
	o := &objString{val: "c30"}
	o2 := &objString{val: "c30"}
	s, k := sourceString(), "c20"
	_, _, _ = o2, s, k
	setString(o, k)
	sinkString(o.val)
}

var flowVariants = map[string]func(){
	"flow_int": flow_int,
	"ctrl_int": ctrl_int,
	"ctrl2_int": ctrl2_int,
	"flow_string": flow_string,
	"ctrl_string": ctrl_string,
	"ctrl2_string": ctrl2_string,
}
