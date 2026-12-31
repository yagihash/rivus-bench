package main

import rt "github.com/yagihash/rivus-bench/harness/rt/go"

// origin--new-iface-elem: for each type a flow function and two controls, each of which differs from it in one line.

type MetaInt struct{ m map[string]int }

func (x *MetaInt) set(key string, v int) {rt.P("fixture.go:9:19 MetaInt.set")
	x.m[key] = v
}

type NodeInt interface{ meta() *MetaInt }

type fileInt struct{ mt *MetaInt }

func (f *fileInt) meta() *MetaInt {rt.P("fixture.go:17:19 fileInt.meta")
	return f.mt
}

type DirInt struct{ ents []NodeInt }

func newDirInt() *DirInt {rt.P("fixture.go:23:6 newDirInt")
	return &DirInt{ents: []NodeInt{&fileInt{&MetaInt{map[string]int{"k": 30}}}, &fileInt{&MetaInt{map[string]int{"k": 30}}}}}
}

func (d *DirInt) open(i int) NodeInt {rt.P("fixture.go:27:18 DirInt.open")
	return d.ents[i]
}

func flow_int() {rt.P("fixture.go:31:6 flow_int")
	s := source()
	d := newDirInt()
	d2 := newDirInt()
	_ = d2
	((d.open(0)).meta()).set("k", s)
	sink(((d.open(0)).meta()).m["k"])
}

func ctrl_int() {rt.P("fixture.go:40:6 ctrl_int")
	s := source()
	d := newDirInt()
	d2 := newDirInt()
	_ = d2
	((d2.open(0)).meta()).set("k", s)
	sink(((d.open(0)).meta()).m["k"])
}

func ctrl2_int() {rt.P("fixture.go:49:6 ctrl2_int")
	s := source()
	d := newDirInt()
	d2 := newDirInt()
	_ = d2
	((d.open(1)).meta()).set("k", s)
	sink(((d.open(0)).meta()).m["k"])
}

type MetaString struct{ m map[string]string }

func (x *MetaString) set(key string, v string) {rt.P("fixture.go:60:22 MetaString.set")
	x.m[key] = v
}

type NodeString interface{ meta() *MetaString }

type fileString struct{ mt *MetaString }

func (f *fileString) meta() *MetaString {rt.P("fixture.go:68:22 fileString.meta")
	return f.mt
}

type DirString struct{ ents []NodeString }

func newDirString() *DirString {rt.P("fixture.go:74:6 newDirString")
	return &DirString{ents: []NodeString{&fileString{&MetaString{map[string]string{"k": "c30"}}}, &fileString{&MetaString{map[string]string{"k": "c30"}}}}}
}

func (d *DirString) open(i int) NodeString {rt.P("fixture.go:78:21 DirString.open")
	return d.ents[i]
}

func flow_string() {rt.P("fixture.go:82:6 flow_string")
	s := sourceString()
	d := newDirString()
	d2 := newDirString()
	_ = d2
	((d.open(0)).meta()).set("k", s)
	sinkString(((d.open(0)).meta()).m["k"])
}

func ctrl_string() {rt.P("fixture.go:91:6 ctrl_string")
	s := sourceString()
	d := newDirString()
	d2 := newDirString()
	_ = d2
	((d2.open(0)).meta()).set("k", s)
	sinkString(((d.open(0)).meta()).m["k"])
}

func ctrl2_string() {rt.P("fixture.go:100:6 ctrl2_string")
	s := sourceString()
	d := newDirString()
	d2 := newDirString()
	_ = d2
	((d.open(1)).meta()).set("k", s)
	sinkString(((d.open(0)).meta()).m["k"])
}

var flowVariants = map[string]func(){
	"flow_int": flow_int,
	"ctrl_int": ctrl_int,
	"ctrl2_int": ctrl2_int,
	"flow_string": flow_string,
	"ctrl_string": ctrl_string,
	"ctrl2_string": ctrl2_string,
}
