package main

import rt "github.com/yagihash/rivus-bench/harness/rt/go"

// origin--elem-whole: for each type a flow function and two controls, each of which differs from it in one line.

type MetaInt struct{ m map[string]int }

func (x *MetaInt) set(key string, v int) {rt.P("fixture.go:9:19 MetaInt.set")
	x.m[key] = v
}

type NodeInt interface{ meta() *MetaInt }

type fileInt struct{ mt *MetaInt }

func (f *fileInt) meta() *MetaInt {rt.P("fixture.go:17:19 fileInt.meta")
	return f.mt
}

type entInt struct {
	name string
	node NodeInt
}

type DirInt struct{ ents []entInt }

func (d *DirInt) whole(name string) entInt {rt.P("fixture.go:28:18 DirInt.whole")
	for _, e := range d.ents {
		if e.name == name {
			return e
		}
	}
	return entInt{}
}

func flow_int() {rt.P("fixture.go:37:6 flow_int")
	s, k := source(), 20
	_, _ = s, k
	d := &DirInt{[]entInt{{"a", &fileInt{&MetaInt{map[string]int{"k": 30}}}}, {"b", &fileInt{&MetaInt{map[string]int{"k": 30}}}}}}
	((d.whole("a")).node.meta()).set("k", s)
	sink(((d.whole("a")).node.meta()).m["k"])
}

func ctrl_int() {rt.P("fixture.go:45:6 ctrl_int")
	s, k := source(), 20
	_, _ = s, k
	d := &DirInt{[]entInt{{"a", &fileInt{&MetaInt{map[string]int{"k": 30}}}}, {"b", &fileInt{&MetaInt{map[string]int{"k": 30}}}}}}
	((d.whole("b")).node.meta()).set("k", s)
	sink(((d.whole("a")).node.meta()).m["k"])
}

func ctrl2_int() {rt.P("fixture.go:53:6 ctrl2_int")
	s, k := source(), 20
	_, _ = s, k
	d := &DirInt{[]entInt{{"a", &fileInt{&MetaInt{map[string]int{"k": 30}}}}, {"b", &fileInt{&MetaInt{map[string]int{"k": 30}}}}}}
	((d.whole("a")).node.meta()).set("k", k)
	sink(((d.whole("a")).node.meta()).m["k"])
}

type MetaString struct{ m map[string]string }

func (x *MetaString) set(key string, v string) {rt.P("fixture.go:63:22 MetaString.set")
	x.m[key] = v
}

type NodeString interface{ meta() *MetaString }

type fileString struct{ mt *MetaString }

func (f *fileString) meta() *MetaString {rt.P("fixture.go:71:22 fileString.meta")
	return f.mt
}

type entString struct {
	name string
	node NodeString
}

type DirString struct{ ents []entString }

func (d *DirString) whole(name string) entString {rt.P("fixture.go:82:21 DirString.whole")
	for _, e := range d.ents {
		if e.name == name {
			return e
		}
	}
	return entString{}
}

func flow_string() {rt.P("fixture.go:91:6 flow_string")
	s, k := sourceString(), "c20"
	_, _ = s, k
	d := &DirString{[]entString{{"a", &fileString{&MetaString{map[string]string{"k": "c30"}}}}, {"b", &fileString{&MetaString{map[string]string{"k": "c30"}}}}}}
	((d.whole("a")).node.meta()).set("k", s)
	sinkString(((d.whole("a")).node.meta()).m["k"])
}

func ctrl_string() {rt.P("fixture.go:99:6 ctrl_string")
	s, k := sourceString(), "c20"
	_, _ = s, k
	d := &DirString{[]entString{{"a", &fileString{&MetaString{map[string]string{"k": "c30"}}}}, {"b", &fileString{&MetaString{map[string]string{"k": "c30"}}}}}}
	((d.whole("b")).node.meta()).set("k", s)
	sinkString(((d.whole("a")).node.meta()).m["k"])
}

func ctrl2_string() {rt.P("fixture.go:107:6 ctrl2_string")
	s, k := sourceString(), "c20"
	_, _ = s, k
	d := &DirString{[]entString{{"a", &fileString{&MetaString{map[string]string{"k": "c30"}}}}, {"b", &fileString{&MetaString{map[string]string{"k": "c30"}}}}}}
	((d.whole("a")).node.meta()).set("k", k)
	sinkString(((d.whole("a")).node.meta()).m["k"])
}

var flowVariants = map[string]func(){
	"flow_int": flow_int,
	"ctrl_int": ctrl_int,
	"ctrl2_int": ctrl2_int,
	"flow_string": flow_string,
	"ctrl_string": ctrl_string,
	"ctrl2_string": ctrl2_string,
}
