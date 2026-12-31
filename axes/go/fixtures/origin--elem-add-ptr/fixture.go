package main

import rt "github.com/yagihash/rivus-bench/harness/rt/go"

// origin--elem-add-ptr: for each type a flow function and two controls, each of which differs from it in one line.

type MetaInt struct{ m map[string]int }

func (x *MetaInt) set(key string, v int) {rt.P("fixture.go:9:19 MetaInt.set")
	x.m[key] = v
}

type fileInt struct{ mt *MetaInt }

func (f *fileInt) meta() *MetaInt {rt.P("fixture.go:15:19 fileInt.meta")
	return f.mt
}

type entInt struct {
	name string
	node *fileInt
}

type DirInt struct{ ents []entInt }

func (d *DirInt) add(name string, n *fileInt) {rt.P("fixture.go:26:18 DirInt.add")
	d.ents = append(d.ents, entInt{name, n})
}

func (d *DirInt) open(i int) *fileInt {rt.P("fixture.go:30:18 DirInt.open")
	return d.ents[i].node
}

func flow_int() {rt.P("fixture.go:34:6 flow_int")
	s, k := source(), 20
	_, _ = s, k
	d := &DirInt{}
	n := &fileInt{&MetaInt{map[string]int{"k": 30}}}
	n2 := &fileInt{&MetaInt{map[string]int{"k": 30}}}
	d.add("a", n)
	d.add("b", n2)
	((d.open(0)).meta()).set("k", s)
	sink(((d.open(0)).meta()).m["k"])
}

func ctrl_int() {rt.P("fixture.go:46:6 ctrl_int")
	s, k := source(), 20
	_, _ = s, k
	d := &DirInt{}
	n := &fileInt{&MetaInt{map[string]int{"k": 30}}}
	n2 := &fileInt{&MetaInt{map[string]int{"k": 30}}}
	d.add("a", n)
	d.add("b", n2)
	((d.open(1)).meta()).set("k", s)
	sink(((d.open(0)).meta()).m["k"])
}

func ctrl2_int() {rt.P("fixture.go:58:6 ctrl2_int")
	s, k := source(), 20
	_, _ = s, k
	d := &DirInt{}
	n := &fileInt{&MetaInt{map[string]int{"k": 30}}}
	n2 := &fileInt{&MetaInt{map[string]int{"k": 30}}}
	d.add("a", n)
	d.add("b", n2)
	((d.open(0)).meta()).set("k", k)
	sink(((d.open(0)).meta()).m["k"])
}

type MetaString struct{ m map[string]string }

func (x *MetaString) set(key string, v string) {rt.P("fixture.go:72:22 MetaString.set")
	x.m[key] = v
}

type fileString struct{ mt *MetaString }

func (f *fileString) meta() *MetaString {rt.P("fixture.go:78:22 fileString.meta")
	return f.mt
}

type entString struct {
	name string
	node *fileString
}

type DirString struct{ ents []entString }

func (d *DirString) add(name string, n *fileString) {rt.P("fixture.go:89:21 DirString.add")
	d.ents = append(d.ents, entString{name, n})
}

func (d *DirString) open(i int) *fileString {rt.P("fixture.go:93:21 DirString.open")
	return d.ents[i].node
}

func flow_string() {rt.P("fixture.go:97:6 flow_string")
	s, k := sourceString(), "c20"
	_, _ = s, k
	d := &DirString{}
	n := &fileString{&MetaString{map[string]string{"k": "c30"}}}
	n2 := &fileString{&MetaString{map[string]string{"k": "c30"}}}
	d.add("a", n)
	d.add("b", n2)
	((d.open(0)).meta()).set("k", s)
	sinkString(((d.open(0)).meta()).m["k"])
}

func ctrl_string() {rt.P("fixture.go:109:6 ctrl_string")
	s, k := sourceString(), "c20"
	_, _ = s, k
	d := &DirString{}
	n := &fileString{&MetaString{map[string]string{"k": "c30"}}}
	n2 := &fileString{&MetaString{map[string]string{"k": "c30"}}}
	d.add("a", n)
	d.add("b", n2)
	((d.open(1)).meta()).set("k", s)
	sinkString(((d.open(0)).meta()).m["k"])
}

func ctrl2_string() {rt.P("fixture.go:121:6 ctrl2_string")
	s, k := sourceString(), "c20"
	_, _ = s, k
	d := &DirString{}
	n := &fileString{&MetaString{map[string]string{"k": "c30"}}}
	n2 := &fileString{&MetaString{map[string]string{"k": "c30"}}}
	d.add("a", n)
	d.add("b", n2)
	((d.open(0)).meta()).set("k", k)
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
