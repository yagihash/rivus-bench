package main

import rt "github.com/yagihash/rivus-bench/harness/rt/go"

// depth--fldfn-6: for each type a flow function and two controls, each of which differs from it in one line.

type lv1Int struct{ a, b int }

type lv2Int struct{ x lv1Int }

type lv3Int struct{ x lv2Int }

type lv4Int struct{ x lv3Int }

type lv5Int struct{ x lv4Int }

type lv6Int struct{ x lv5Int }

func putInt(o *lv6Int, v int) {rt.P("fixture.go:19:6 putInt")
	o.x.x.x.x.x.a = v
}

func getInt(o *lv6Int) int {rt.P("fixture.go:23:6 getInt")
	return o.x.x.x.x.x.a
}

func getBInt(o *lv6Int) int {rt.P("fixture.go:27:6 getBInt")
	return o.x.x.x.x.x.b
}

func flow_int() {rt.P("fixture.go:31:6 flow_int")
	s, k := source(), 20
	_, _ = s, k
	o := &lv6Int{}
	putInt(o, s)
	sink(getInt(o))
}

func ctrl_int() {rt.P("fixture.go:39:6 ctrl_int")
	s, k := source(), 20
	_, _ = s, k
	o := &lv6Int{}
	putInt(o, s)
	sink(getBInt(o))
}

func ctrl2_int() {rt.P("fixture.go:47:6 ctrl2_int")
	s, k := source(), 20
	_, _ = s, k
	o := &lv6Int{}
	putInt(o, k)
	sink(getInt(o))
}

type lv1String struct{ a, b string }

type lv2String struct{ x lv1String }

type lv3String struct{ x lv2String }

type lv4String struct{ x lv3String }

type lv5String struct{ x lv4String }

type lv6String struct{ x lv5String }

func putString(o *lv6String, v string) {rt.P("fixture.go:67:6 putString")
	o.x.x.x.x.x.a = v
}

func getString(o *lv6String) string {rt.P("fixture.go:71:6 getString")
	return o.x.x.x.x.x.a
}

func getBString(o *lv6String) string {rt.P("fixture.go:75:6 getBString")
	return o.x.x.x.x.x.b
}

func flow_string() {rt.P("fixture.go:79:6 flow_string")
	s, k := sourceString(), "c20"
	_, _ = s, k
	o := &lv6String{}
	putString(o, s)
	sinkString(getString(o))
}

func ctrl_string() {rt.P("fixture.go:87:6 ctrl_string")
	s, k := sourceString(), "c20"
	_, _ = s, k
	o := &lv6String{}
	putString(o, s)
	sinkString(getBString(o))
}

func ctrl2_string() {rt.P("fixture.go:95:6 ctrl2_string")
	s, k := sourceString(), "c20"
	_, _ = s, k
	o := &lv6String{}
	putString(o, k)
	sinkString(getString(o))
}

var flowVariants = map[string]func(){
	"flow_int": flow_int,
	"ctrl_int": ctrl_int,
	"ctrl2_int": ctrl2_int,
	"flow_string": flow_string,
	"ctrl_string": ctrl_string,
	"ctrl2_string": ctrl2_string,
}
