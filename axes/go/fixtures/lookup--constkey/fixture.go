package main

import rt "github.com/yagihash/rivus-bench/harness/rt/go"

// lookup--constkey: for each type a flow function and its control, which differs from it in one line.

type slotInt struct {
	k string
	v int
}

type storeInt struct{ slots []slotInt }

func (s *storeInt) set(k string, v int) {rt.P("fixture.go:14:20 storeInt.set")
	for i := range s.slots {
		if s.slots[i].k == k {
			s.slots[i].v = v
		}
	}
}

func (s *storeInt) get(k string) int {rt.P("fixture.go:22:20 storeInt.get")
	for i := range s.slots {
		if s.slots[i].k == k {
			return s.slots[i].v
		}
	}
	return 30
}

func flow_int() {rt.P("fixture.go:31:6 flow_int")
	s := &storeInt{[]slotInt{{"a", 30}, {"b", 30}}}
	s.set("a", source())
	s.set("b", 20)
	sink(s.get("a"))
}

func ctrl_int() {rt.P("fixture.go:38:6 ctrl_int")
	s := &storeInt{[]slotInt{{"a", 30}, {"b", 30}}}
	s.set("a", source())
	s.set("b", 20)
	sink(s.get("b"))
}

type slotString struct {
	k string
	v string
}

type storeString struct{ slots []slotString }

func (s *storeString) set(k string, v string) {rt.P("fixture.go:52:23 storeString.set")
	for i := range s.slots {
		if s.slots[i].k == k {
			s.slots[i].v = v
		}
	}
}

func (s *storeString) get(k string) string {rt.P("fixture.go:60:23 storeString.get")
	for i := range s.slots {
		if s.slots[i].k == k {
			return s.slots[i].v
		}
	}
	return "c30"
}

func flow_string() {rt.P("fixture.go:69:6 flow_string")
	s := &storeString{[]slotString{{"a", "c30"}, {"b", "c30"}}}
	s.set("a", sourceString())
	s.set("b", "c20")
	sinkString(s.get("a"))
}

func ctrl_string() {rt.P("fixture.go:76:6 ctrl_string")
	s := &storeString{[]slotString{{"a", "c30"}, {"b", "c30"}}}
	s.set("a", sourceString())
	s.set("b", "c20")
	sinkString(s.get("b"))
}

var flowVariants = map[string]func(){
	"flow_int": flow_int,
	"ctrl_int": ctrl_int,
	"flow_string": flow_string,
	"ctrl_string": ctrl_string,
}
