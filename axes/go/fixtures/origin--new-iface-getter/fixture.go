package main

import rt "github.com/yagihash/rivus-bench/harness/rt/go"

// origin--new-iface-getter: for each type a flow function and two controls, each of which differs from it in one line.

type MetaInt struct{ m map[string]int }

func (x *MetaInt) set(key string, v int) {rt.P("fixture.go:9:19 MetaInt.set")
	x.m[key] = v
}

type NodeInt interface{ meta() *MetaInt }

type fileInt struct{ mt *MetaInt }

func (f *fileInt) meta() *MetaInt {rt.P("fixture.go:17:19 fileInt.meta")
	return f.mt
}

type BoxInt struct{ n, o NodeInt }

func newBoxInt() *BoxInt {rt.P("fixture.go:23:6 newBoxInt")
	return &BoxInt{n: &fileInt{&MetaInt{map[string]int{"k": 30}}}, o: &fileInt{&MetaInt{map[string]int{"k": 30}}}}
}

func (b *BoxInt) get() NodeInt {rt.P("fixture.go:27:18 BoxInt.get")
	return b.n
}

func (b *BoxInt) other() NodeInt {rt.P("fixture.go:31:18 BoxInt.other")
	return b.o
}

func flow_int() {rt.P("fixture.go:35:6 flow_int")
	s := source()
	b := newBoxInt()
	b2 := newBoxInt()
	_ = b2
	((b.get()).meta()).set("k", s)
	sink(((b.get()).meta()).m["k"])
}

func ctrl_int() {rt.P("fixture.go:44:6 ctrl_int")
	s := source()
	b := newBoxInt()
	b2 := newBoxInt()
	_ = b2
	((b2.get()).meta()).set("k", s)
	sink(((b.get()).meta()).m["k"])
}

func ctrl2_int() {rt.P("fixture.go:53:6 ctrl2_int")
	s := source()
	b := newBoxInt()
	b2 := newBoxInt()
	_ = b2
	((b.other()).meta()).set("k", s)
	sink(((b.get()).meta()).m["k"])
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

type BoxString struct{ n, o NodeString }

func newBoxString() *BoxString {rt.P("fixture.go:78:6 newBoxString")
	return &BoxString{n: &fileString{&MetaString{map[string]string{"k": "c30"}}}, o: &fileString{&MetaString{map[string]string{"k": "c30"}}}}
}

func (b *BoxString) get() NodeString {rt.P("fixture.go:82:21 BoxString.get")
	return b.n
}

func (b *BoxString) other() NodeString {rt.P("fixture.go:86:21 BoxString.other")
	return b.o
}

func flow_string() {rt.P("fixture.go:90:6 flow_string")
	s := sourceString()
	b := newBoxString()
	b2 := newBoxString()
	_ = b2
	((b.get()).meta()).set("k", s)
	sinkString(((b.get()).meta()).m["k"])
}

func ctrl_string() {rt.P("fixture.go:99:6 ctrl_string")
	s := sourceString()
	b := newBoxString()
	b2 := newBoxString()
	_ = b2
	((b2.get()).meta()).set("k", s)
	sinkString(((b.get()).meta()).m["k"])
}

func ctrl2_string() {rt.P("fixture.go:108:6 ctrl2_string")
	s := sourceString()
	b := newBoxString()
	b2 := newBoxString()
	_ = b2
	((b.other()).meta()).set("k", s)
	sinkString(((b.get()).meta()).m["k"])
}

var flowVariants = map[string]func(){
	"flow_int": flow_int,
	"ctrl_int": ctrl_int,
	"ctrl2_int": ctrl2_int,
	"flow_string": flow_string,
	"ctrl_string": ctrl_string,
	"ctrl2_string": ctrl2_string,
}
