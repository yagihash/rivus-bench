package main

import rt "github.com/yagihash/rivus-bench/harness/rt/go"

// origin--elem-put-index: for each type a flow function and two controls, each of which differs from it in one line.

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

func (d *DirInt) open(i int) NodeInt {rt.P("fixture.go:28:18 DirInt.open")
	return d.ents[i].node
}

func setInt(d *DirInt, e entInt) {rt.P("fixture.go:32:6 setInt")
	d.ents[0] = e
}

func flow_int() {rt.P("fixture.go:36:6 flow_int")
	s, k := source(), 20
	_, _ = s, k
	n := &fileInt{&MetaInt{map[string]int{"k": 30}}}
	n2 := &fileInt{&MetaInt{map[string]int{"k": 30}}}
	d := &DirInt{ents: []entInt{{}, {"b", n2}}}
	e := entInt{"a", n}
	setInt(d, e)
	((d.open(0)).meta()).set("k", s)
	sink(((d.open(0)).meta()).m["k"])
}

func ctrl_int() {rt.P("fixture.go:48:6 ctrl_int")
	s, k := source(), 20
	_, _ = s, k
	n := &fileInt{&MetaInt{map[string]int{"k": 30}}}
	n2 := &fileInt{&MetaInt{map[string]int{"k": 30}}}
	d := &DirInt{ents: []entInt{{}, {"b", n2}}}
	e := entInt{"a", n}
	setInt(d, e)
	((d.open(1)).meta()).set("k", s)
	sink(((d.open(0)).meta()).m["k"])
}

func ctrl2_int() {rt.P("fixture.go:60:6 ctrl2_int")
	s, k := source(), 20
	_, _ = s, k
	n := &fileInt{&MetaInt{map[string]int{"k": 30}}}
	n2 := &fileInt{&MetaInt{map[string]int{"k": 30}}}
	d := &DirInt{ents: []entInt{{}, {"b", n2}}}
	e := entInt{"a", n}
	setInt(d, e)
	((d.open(0)).meta()).set("k", k)
	sink(((d.open(0)).meta()).m["k"])
}

type MetaString struct{ m map[string]string }

func (x *MetaString) set(key string, v string) {rt.P("fixture.go:74:22 MetaString.set")
	x.m[key] = v
}

type NodeString interface{ meta() *MetaString }

type fileString struct{ mt *MetaString }

func (f *fileString) meta() *MetaString {rt.P("fixture.go:82:22 fileString.meta")
	return f.mt
}

type entString struct {
	name string
	node NodeString
}

type DirString struct{ ents []entString }

func (d *DirString) open(i int) NodeString {rt.P("fixture.go:93:21 DirString.open")
	return d.ents[i].node
}

func setString(d *DirString, e entString) {rt.P("fixture.go:97:6 setString")
	d.ents[0] = e
}

func flow_string() {rt.P("fixture.go:101:6 flow_string")
	s, k := sourceString(), "c20"
	_, _ = s, k
	n := &fileString{&MetaString{map[string]string{"k": "c30"}}}
	n2 := &fileString{&MetaString{map[string]string{"k": "c30"}}}
	d := &DirString{ents: []entString{{}, {"b", n2}}}
	e := entString{"a", n}
	setString(d, e)
	((d.open(0)).meta()).set("k", s)
	sinkString(((d.open(0)).meta()).m["k"])
}

func ctrl_string() {rt.P("fixture.go:113:6 ctrl_string")
	s, k := sourceString(), "c20"
	_, _ = s, k
	n := &fileString{&MetaString{map[string]string{"k": "c30"}}}
	n2 := &fileString{&MetaString{map[string]string{"k": "c30"}}}
	d := &DirString{ents: []entString{{}, {"b", n2}}}
	e := entString{"a", n}
	setString(d, e)
	((d.open(1)).meta()).set("k", s)
	sinkString(((d.open(0)).meta()).m["k"])
}

func ctrl2_string() {rt.P("fixture.go:125:6 ctrl2_string")
	s, k := sourceString(), "c20"
	_, _ = s, k
	n := &fileString{&MetaString{map[string]string{"k": "c30"}}}
	n2 := &fileString{&MetaString{map[string]string{"k": "c30"}}}
	d := &DirString{ents: []entString{{}, {"b", n2}}}
	e := entString{"a", n}
	setString(d, e)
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
