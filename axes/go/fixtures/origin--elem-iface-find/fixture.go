package main

import rt "github.com/yagihash/rivus-bench/harness/rt/go"

// origin--elem-iface-find: for each type a flow function and two controls, each of which differs from it in one line.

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

func (d *DirInt) find(name string) NodeInt {rt.P("fixture.go:28:18 DirInt.find")
	for _, e := range d.ents {
		if e.name == name {
			return e.node
		}
	}
	return nil
}

func flow_int() {rt.P("fixture.go:37:6 flow_int")
	s, k := source(), 20
	_, _ = s, k
	d := &DirInt{[]entInt{{"a", &fileInt{&MetaInt{map[string]int{"k": 30}}}}, {"b", &fileInt{&MetaInt{map[string]int{"k": 30}}}}}}
	((d.find("a")).meta()).set("k", s)
	sink(((d.find("a")).meta()).m["k"])
}

func ctrl_int() {rt.P("fixture.go:45:6 ctrl_int")
	s, k := source(), 20
	_, _ = s, k
	d := &DirInt{[]entInt{{"a", &fileInt{&MetaInt{map[string]int{"k": 30}}}}, {"b", &fileInt{&MetaInt{map[string]int{"k": 30}}}}}}
	((d.find("b")).meta()).set("k", s)
	sink(((d.find("a")).meta()).m["k"])
}

func ctrl2_int() {rt.P("fixture.go:53:6 ctrl2_int")
	s, k := source(), 20
	_, _ = s, k
	d := &DirInt{[]entInt{{"a", &fileInt{&MetaInt{map[string]int{"k": 30}}}}, {"b", &fileInt{&MetaInt{map[string]int{"k": 30}}}}}}
	((d.find("a")).meta()).set("k", k)
	sink(((d.find("a")).meta()).m["k"])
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

func (d *DirString) find(name string) NodeString {rt.P("fixture.go:82:21 DirString.find")
	for _, e := range d.ents {
		if e.name == name {
			return e.node
		}
	}
	return nil
}

func flow_string() {rt.P("fixture.go:91:6 flow_string")
	s, k := sourceString(), "c20"
	_, _ = s, k
	d := &DirString{[]entString{{"a", &fileString{&MetaString{map[string]string{"k": "c30"}}}}, {"b", &fileString{&MetaString{map[string]string{"k": "c30"}}}}}}
	((d.find("a")).meta()).set("k", s)
	sinkString(((d.find("a")).meta()).m["k"])
}

func ctrl_string() {rt.P("fixture.go:99:6 ctrl_string")
	s, k := sourceString(), "c20"
	_, _ = s, k
	d := &DirString{[]entString{{"a", &fileString{&MetaString{map[string]string{"k": "c30"}}}}, {"b", &fileString{&MetaString{map[string]string{"k": "c30"}}}}}}
	((d.find("b")).meta()).set("k", s)
	sinkString(((d.find("a")).meta()).m["k"])
}

func ctrl2_string() {rt.P("fixture.go:107:6 ctrl2_string")
	s, k := sourceString(), "c20"
	_, _ = s, k
	d := &DirString{[]entString{{"a", &fileString{&MetaString{map[string]string{"k": "c30"}}}}, {"b", &fileString{&MetaString{map[string]string{"k": "c30"}}}}}}
	((d.find("a")).meta()).set("k", k)
	sinkString(((d.find("a")).meta()).m["k"])
}

var flowVariants = map[string]func(){
	"flow_int": flow_int,
	"ctrl_int": ctrl_int,
	"ctrl2_int": ctrl2_int,
	"flow_string": flow_string,
	"ctrl_string": ctrl_string,
	"ctrl2_string": ctrl2_string,
}
