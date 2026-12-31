package main

import rt "github.com/yagihash/rivus-bench/harness/rt/go"

// origin--ret-both-structs: for each type a flow function and two controls, each of which differs from it in one line.

type entInt struct{ v int }

type LogsInt struct{ all []entInt }

type obsInt struct{ logs *LogsInt }

func (x *obsInt) write(v int) {rt.P("fixture.go:13:18 obsInt.write")
	x.logs.all = append(x.logs.all, entInt{v})
}

type CoreInt interface{ write(int) }

func mkInt() (CoreInt, *LogsInt) {rt.P("fixture.go:19:6 mkInt")
	o := &LogsInt{all: []entInt{{v: 30}}}
	return &obsInt{logs: o}, o
}

func flow_int() {rt.P("fixture.go:24:6 flow_int")
	c, o := mkInt()
	c2, o2 := mkInt()
	s, k := source(), 20
	_, _, _, _, _ = o, c2, o2, s, k
	c.write(s)
	sink(o.all[len(o.all)-1].v)
}

func ctrl_int() {rt.P("fixture.go:33:6 ctrl_int")
	c, o := mkInt()
	c2, o2 := mkInt()
	s, k := source(), 20
	_, _, _, _, _ = o, c2, o2, s, k
	c.write(s)
	sink(o2.all[len(o2.all)-1].v)
}

func ctrl2_int() {rt.P("fixture.go:42:6 ctrl2_int")
	c, o := mkInt()
	c2, o2 := mkInt()
	s, k := source(), 20
	_, _, _, _, _ = o, c2, o2, s, k
	c.write(k)
	sink(o.all[len(o.all)-1].v)
}

type entString struct{ v string }

type LogsString struct{ all []entString }

type obsString struct{ logs *LogsString }

func (x *obsString) write(v string) {rt.P("fixture.go:57:21 obsString.write")
	x.logs.all = append(x.logs.all, entString{v})
}

type CoreString interface{ write(string) }

func mkString() (CoreString, *LogsString) {rt.P("fixture.go:63:6 mkString")
	o := &LogsString{all: []entString{{v: "c30"}}}
	return &obsString{logs: o}, o
}

func flow_string() {rt.P("fixture.go:68:6 flow_string")
	c, o := mkString()
	c2, o2 := mkString()
	s, k := sourceString(), "c20"
	_, _, _, _, _ = o, c2, o2, s, k
	c.write(s)
	sinkString(o.all[len(o.all)-1].v)
}

func ctrl_string() {rt.P("fixture.go:77:6 ctrl_string")
	c, o := mkString()
	c2, o2 := mkString()
	s, k := sourceString(), "c20"
	_, _, _, _, _ = o, c2, o2, s, k
	c.write(s)
	sinkString(o2.all[len(o2.all)-1].v)
}

func ctrl2_string() {rt.P("fixture.go:86:6 ctrl2_string")
	c, o := mkString()
	c2, o2 := mkString()
	s, k := sourceString(), "c20"
	_, _, _, _, _ = o, c2, o2, s, k
	c.write(k)
	sinkString(o.all[len(o.all)-1].v)
}

var flowVariants = map[string]func(){
	"flow_int": flow_int,
	"ctrl_int": ctrl_int,
	"ctrl2_int": ctrl2_int,
	"flow_string": flow_string,
	"ctrl_string": ctrl_string,
	"ctrl2_string": ctrl2_string,
}
