package main

import rt "github.com/yagihash/rivus-bench/harness/rt/go"

// origin--new-ptr-field: for each type a flow function and two controls, each of which differs from it in one line.

type MetaInt struct{ m map[string]int }

func (x *MetaInt) set(key string, v int) {rt.P("fixture.go:9:19 MetaInt.set")
	x.m[key] = v
}

type fileInt struct{ mt *MetaInt }

func (f *fileInt) meta() *MetaInt {rt.P("fixture.go:15:19 fileInt.meta")
	return f.mt
}

type BoxInt struct{ n, o *fileInt }

func newBoxInt() *BoxInt {rt.P("fixture.go:21:6 newBoxInt")
	return &BoxInt{n: &fileInt{&MetaInt{map[string]int{"k": 30}}}, o: &fileInt{&MetaInt{map[string]int{"k": 30}}}}
}

func flow_int() {rt.P("fixture.go:25:6 flow_int")
	s := source()
	b := newBoxInt()
	b2 := newBoxInt()
	_ = b2
	(b.n.meta()).set("k", s)
	sink((b.n.meta()).m["k"])
}

func ctrl_int() {rt.P("fixture.go:34:6 ctrl_int")
	s := source()
	b := newBoxInt()
	b2 := newBoxInt()
	_ = b2
	(b2.n.meta()).set("k", s)
	sink((b.n.meta()).m["k"])
}

func ctrl2_int() {rt.P("fixture.go:43:6 ctrl2_int")
	s := source()
	b := newBoxInt()
	b2 := newBoxInt()
	_ = b2
	(b.o.meta()).set("k", s)
	sink((b.n.meta()).m["k"])
}

type MetaString struct{ m map[string]string }

func (x *MetaString) set(key string, v string) {rt.P("fixture.go:54:22 MetaString.set")
	x.m[key] = v
}

type fileString struct{ mt *MetaString }

func (f *fileString) meta() *MetaString {rt.P("fixture.go:60:22 fileString.meta")
	return f.mt
}

type BoxString struct{ n, o *fileString }

func newBoxString() *BoxString {rt.P("fixture.go:66:6 newBoxString")
	return &BoxString{n: &fileString{&MetaString{map[string]string{"k": "c30"}}}, o: &fileString{&MetaString{map[string]string{"k": "c30"}}}}
}

func flow_string() {rt.P("fixture.go:70:6 flow_string")
	s := sourceString()
	b := newBoxString()
	b2 := newBoxString()
	_ = b2
	(b.n.meta()).set("k", s)
	sinkString((b.n.meta()).m["k"])
}

func ctrl_string() {rt.P("fixture.go:79:6 ctrl_string")
	s := sourceString()
	b := newBoxString()
	b2 := newBoxString()
	_ = b2
	(b2.n.meta()).set("k", s)
	sinkString((b.n.meta()).m["k"])
}

func ctrl2_string() {rt.P("fixture.go:88:6 ctrl2_string")
	s := sourceString()
	b := newBoxString()
	b2 := newBoxString()
	_ = b2
	(b.o.meta()).set("k", s)
	sinkString((b.n.meta()).m["k"])
}

var flowVariants = map[string]func(){
	"flow_int": flow_int,
	"ctrl_int": ctrl_int,
	"ctrl2_int": ctrl2_int,
	"flow_string": flow_string,
	"ctrl_string": ctrl_string,
	"ctrl2_string": ctrl2_string,
}
