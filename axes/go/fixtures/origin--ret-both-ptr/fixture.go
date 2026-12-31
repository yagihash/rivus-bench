package main

import rt "github.com/yagihash/rivus-bench/harness/rt/go"

// origin--ret-both-ptr: for each type a flow function and two controls, each of which differs from it in one line.

type LogsInt struct{ last int }

type obsInt struct{ logs *LogsInt }

func (x *obsInt) write(v int) {rt.P("fixture.go:11:18 obsInt.write")
	x.logs.last = v
}

func mkInt() (*obsInt, *LogsInt) {rt.P("fixture.go:15:6 mkInt")
	o := &LogsInt{last: 30}
	return &obsInt{logs: o}, o
}

func flow_int() {rt.P("fixture.go:20:6 flow_int")
	c, o := mkInt()
	c2, o2 := mkInt()
	s, k := source(), 20
	_, _, _, _, _ = o, c2, o2, s, k
	c.write(s)
	sink(o.last)
}

func ctrl_int() {rt.P("fixture.go:29:6 ctrl_int")
	c, o := mkInt()
	c2, o2 := mkInt()
	s, k := source(), 20
	_, _, _, _, _ = o, c2, o2, s, k
	c.write(s)
	sink(o2.last)
}

func ctrl2_int() {rt.P("fixture.go:38:6 ctrl2_int")
	c, o := mkInt()
	c2, o2 := mkInt()
	s, k := source(), 20
	_, _, _, _, _ = o, c2, o2, s, k
	c.write(k)
	sink(o.last)
}

type LogsString struct{ last string }

type obsString struct{ logs *LogsString }

func (x *obsString) write(v string) {rt.P("fixture.go:51:21 obsString.write")
	x.logs.last = v
}

func mkString() (*obsString, *LogsString) {rt.P("fixture.go:55:6 mkString")
	o := &LogsString{last: "c30"}
	return &obsString{logs: o}, o
}

func flow_string() {rt.P("fixture.go:60:6 flow_string")
	c, o := mkString()
	c2, o2 := mkString()
	s, k := sourceString(), "c20"
	_, _, _, _, _ = o, c2, o2, s, k
	c.write(s)
	sinkString(o.last)
}

func ctrl_string() {rt.P("fixture.go:69:6 ctrl_string")
	c, o := mkString()
	c2, o2 := mkString()
	s, k := sourceString(), "c20"
	_, _, _, _, _ = o, c2, o2, s, k
	c.write(s)
	sinkString(o2.last)
}

func ctrl2_string() {rt.P("fixture.go:78:6 ctrl2_string")
	c, o := mkString()
	c2, o2 := mkString()
	s, k := sourceString(), "c20"
	_, _, _, _, _ = o, c2, o2, s, k
	c.write(k)
	sinkString(o.last)
}

var flowVariants = map[string]func(){
	"flow_int": flow_int,
	"ctrl_int": ctrl_int,
	"ctrl2_int": ctrl2_int,
	"flow_string": flow_string,
	"ctrl_string": ctrl_string,
	"ctrl2_string": ctrl2_string,
}
