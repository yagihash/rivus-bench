package main

import rt "github.com/yagihash/rivus-bench/harness/rt/go"

// origin--elem-iface-impls: for each type a flow function and two controls, each of which differs from it in one line.

type MetaInt struct{ m map[string]int }

func (x *MetaInt) set(key string, v int) {rt.P("fixture.go:9:19 MetaInt.set")
	x.m[key] = v
}

type NodeInt interface{ meta() *MetaInt }

type fileInt struct{ mt *MetaInt }

func (f *fileInt) meta() *MetaInt {rt.P("fixture.go:17:19 fileInt.meta")
	return f.mt
}

type memInt struct{ mt *MetaInt }

func (m *memInt) meta() *MetaInt {rt.P("fixture.go:23:18 memInt.meta")
	return m.mt
}

type entInt struct {
	name string
	node NodeInt
}

type DirInt struct{ ents []entInt }

func (d *DirInt) open(i int) NodeInt {rt.P("fixture.go:34:18 DirInt.open")
	return d.ents[i].node
}

func flow_int() {rt.P("fixture.go:38:6 flow_int")
	s, k := source(), 20
	_, _ = s, k
	d := &DirInt{[]entInt{{"a", &fileInt{&MetaInt{map[string]int{"k": 30}}}}, {"b", &memInt{&MetaInt{map[string]int{"k": 30}}}}}}
	((d.open(0)).meta()).set("k", s)
	sink(((d.open(0)).meta()).m["k"])
}

func ctrl_int() {rt.P("fixture.go:46:6 ctrl_int")
	s, k := source(), 20
	_, _ = s, k
	d := &DirInt{[]entInt{{"a", &fileInt{&MetaInt{map[string]int{"k": 30}}}}, {"b", &memInt{&MetaInt{map[string]int{"k": 30}}}}}}
	((d.open(1)).meta()).set("k", s)
	sink(((d.open(0)).meta()).m["k"])
}

func ctrl2_int() {rt.P("fixture.go:54:6 ctrl2_int")
	s, k := source(), 20
	_, _ = s, k
	d := &DirInt{[]entInt{{"a", &fileInt{&MetaInt{map[string]int{"k": 30}}}}, {"b", &memInt{&MetaInt{map[string]int{"k": 30}}}}}}
	((d.open(0)).meta()).set("k", k)
	sink(((d.open(0)).meta()).m["k"])
}

type MetaString struct{ m map[string]string }

func (x *MetaString) set(key string, v string) {rt.P("fixture.go:64:22 MetaString.set")
	x.m[key] = v
}

type NodeString interface{ meta() *MetaString }

type fileString struct{ mt *MetaString }

func (f *fileString) meta() *MetaString {rt.P("fixture.go:72:22 fileString.meta")
	return f.mt
}

type memString struct{ mt *MetaString }

func (m *memString) meta() *MetaString {rt.P("fixture.go:78:21 memString.meta")
	return m.mt
}

type entString struct {
	name string
	node NodeString
}

type DirString struct{ ents []entString }

func (d *DirString) open(i int) NodeString {rt.P("fixture.go:89:21 DirString.open")
	return d.ents[i].node
}

func flow_string() {rt.P("fixture.go:93:6 flow_string")
	s, k := sourceString(), "c20"
	_, _ = s, k
	d := &DirString{[]entString{{"a", &fileString{&MetaString{map[string]string{"k": "c30"}}}}, {"b", &memString{&MetaString{map[string]string{"k": "c30"}}}}}}
	((d.open(0)).meta()).set("k", s)
	sinkString(((d.open(0)).meta()).m["k"])
}

func ctrl_string() {rt.P("fixture.go:101:6 ctrl_string")
	s, k := sourceString(), "c20"
	_, _ = s, k
	d := &DirString{[]entString{{"a", &fileString{&MetaString{map[string]string{"k": "c30"}}}}, {"b", &memString{&MetaString{map[string]string{"k": "c30"}}}}}}
	((d.open(1)).meta()).set("k", s)
	sinkString(((d.open(0)).meta()).m["k"])
}

func ctrl2_string() {rt.P("fixture.go:109:6 ctrl2_string")
	s, k := sourceString(), "c20"
	_, _ = s, k
	d := &DirString{[]entString{{"a", &fileString{&MetaString{map[string]string{"k": "c30"}}}}, {"b", &memString{&MetaString{map[string]string{"k": "c30"}}}}}}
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
