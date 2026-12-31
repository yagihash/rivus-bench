package main

import rt "github.com/yagihash/rivus-bench/harness/rt/go"

// origin--elem-addr-find: for each type a flow function and two controls, each of which differs from it in one line.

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

func (d *DirInt) open(name string) NodeInt {rt.P("fixture.go:28:18 DirInt.open")
	for _, e := range d.ents {
		if e.name == name {
			return e.node
		}
	}
	return nil
}

type MountInt struct {
	p  string
	fs *FSInt
}

type FSInt struct{ root *DirInt }

type TableInt struct{ ms []MountInt }

func (t *TableInt) find(p string) *MountInt {rt.P("fixture.go:46:20 TableInt.find")
	for i := range t.ms {
		if t.ms[i].p == p {
			return &t.ms[i]
		}
	}
	return nil
}

func flow_int() {rt.P("fixture.go:55:6 flow_int")
	s, k := source(), 20
	_, _ = s, k
	n := &fileInt{&MetaInt{map[string]int{"k": 30}}}
	n2 := &fileInt{&MetaInt{map[string]int{"k": 30}}}
	t := &TableInt{[]MountInt{{"/", &FSInt{&DirInt{[]entInt{{"a", n}}}}}, {"/b", &FSInt{&DirInt{[]entInt{{"a", n2}}}}}}}
	(((t.find("/")).fs.root.open("a")).meta()).set("k", s)
	sink((((t.find("/")).fs.root.open("a")).meta()).m["k"])
}

func ctrl_int() {rt.P("fixture.go:65:6 ctrl_int")
	s, k := source(), 20
	_, _ = s, k
	n := &fileInt{&MetaInt{map[string]int{"k": 30}}}
	n2 := &fileInt{&MetaInt{map[string]int{"k": 30}}}
	t := &TableInt{[]MountInt{{"/", &FSInt{&DirInt{[]entInt{{"a", n}}}}}, {"/b", &FSInt{&DirInt{[]entInt{{"a", n2}}}}}}}
	(((t.find("/b")).fs.root.open("a")).meta()).set("k", s)
	sink((((t.find("/")).fs.root.open("a")).meta()).m["k"])
}

func ctrl2_int() {rt.P("fixture.go:75:6 ctrl2_int")
	s, k := source(), 20
	_, _ = s, k
	n := &fileInt{&MetaInt{map[string]int{"k": 30}}}
	n2 := &fileInt{&MetaInt{map[string]int{"k": 30}}}
	t := &TableInt{[]MountInt{{"/", &FSInt{&DirInt{[]entInt{{"a", n}}}}}, {"/b", &FSInt{&DirInt{[]entInt{{"a", n2}}}}}}}
	(((t.find("/")).fs.root.open("a")).meta()).set("k", k)
	sink((((t.find("/")).fs.root.open("a")).meta()).m["k"])
}

type MetaString struct{ m map[string]string }

func (x *MetaString) set(key string, v string) {rt.P("fixture.go:87:22 MetaString.set")
	x.m[key] = v
}

type NodeString interface{ meta() *MetaString }

type fileString struct{ mt *MetaString }

func (f *fileString) meta() *MetaString {rt.P("fixture.go:95:22 fileString.meta")
	return f.mt
}

type entString struct {
	name string
	node NodeString
}

type DirString struct{ ents []entString }

func (d *DirString) open(name string) NodeString {rt.P("fixture.go:106:21 DirString.open")
	for _, e := range d.ents {
		if e.name == name {
			return e.node
		}
	}
	return nil
}

type MountString struct {
	p  string
	fs *FSString
}

type FSString struct{ root *DirString }

type TableString struct{ ms []MountString }

func (t *TableString) find(p string) *MountString {rt.P("fixture.go:124:23 TableString.find")
	for i := range t.ms {
		if t.ms[i].p == p {
			return &t.ms[i]
		}
	}
	return nil
}

func flow_string() {rt.P("fixture.go:133:6 flow_string")
	s, k := sourceString(), "c20"
	_, _ = s, k
	n := &fileString{&MetaString{map[string]string{"k": "c30"}}}
	n2 := &fileString{&MetaString{map[string]string{"k": "c30"}}}
	t := &TableString{[]MountString{{"/", &FSString{&DirString{[]entString{{"a", n}}}}}, {"/b", &FSString{&DirString{[]entString{{"a", n2}}}}}}}
	(((t.find("/")).fs.root.open("a")).meta()).set("k", s)
	sinkString((((t.find("/")).fs.root.open("a")).meta()).m["k"])
}

func ctrl_string() {rt.P("fixture.go:143:6 ctrl_string")
	s, k := sourceString(), "c20"
	_, _ = s, k
	n := &fileString{&MetaString{map[string]string{"k": "c30"}}}
	n2 := &fileString{&MetaString{map[string]string{"k": "c30"}}}
	t := &TableString{[]MountString{{"/", &FSString{&DirString{[]entString{{"a", n}}}}}, {"/b", &FSString{&DirString{[]entString{{"a", n2}}}}}}}
	(((t.find("/b")).fs.root.open("a")).meta()).set("k", s)
	sinkString((((t.find("/")).fs.root.open("a")).meta()).m["k"])
}

func ctrl2_string() {rt.P("fixture.go:153:6 ctrl2_string")
	s, k := sourceString(), "c20"
	_, _ = s, k
	n := &fileString{&MetaString{map[string]string{"k": "c30"}}}
	n2 := &fileString{&MetaString{map[string]string{"k": "c30"}}}
	t := &TableString{[]MountString{{"/", &FSString{&DirString{[]entString{{"a", n}}}}}, {"/b", &FSString{&DirString{[]entString{{"a", n2}}}}}}}
	(((t.find("/")).fs.root.open("a")).meta()).set("k", k)
	sinkString((((t.find("/")).fs.root.open("a")).meta()).m["k"])
}

var flowVariants = map[string]func(){
	"flow_int": flow_int,
	"ctrl_int": ctrl_int,
	"ctrl2_int": ctrl2_int,
	"flow_string": flow_string,
	"ctrl_string": ctrl_string,
	"ctrl2_string": ctrl2_string,
}
