package main

import rt "github.com/yagihash/rivus-bench/harness/rt/go"

// depth--fldfn-4: for each type a flow function and two controls, each of which differs from it in one line.

type lv1Int struct{ a, b int }

type lv2Int struct{ x lv1Int }

type lv3Int struct{ x lv2Int }

type lv4Int struct{ x lv3Int }

func putInt(o *lv4Int, v int) {rt.P("fixture.go:15:6 putInt")
	o.x.x.x.a = v
}

func getInt(o *lv4Int) int {rt.P("fixture.go:19:6 getInt")
	return o.x.x.x.a
}

func getBInt(o *lv4Int) int {rt.P("fixture.go:23:6 getBInt")
	return o.x.x.x.b
}

func flow_int() {rt.P("fixture.go:27:6 flow_int")
	s, k := source(), 20
	_, _ = s, k
	o := &lv4Int{}
	putInt(o, s)
	sink(getInt(o))
}

func ctrl_int() {rt.P("fixture.go:35:6 ctrl_int")
	s, k := source(), 20
	_, _ = s, k
	o := &lv4Int{}
	putInt(o, s)
	sink(getBInt(o))
}

func ctrl2_int() {rt.P("fixture.go:43:6 ctrl2_int")
	s, k := source(), 20
	_, _ = s, k
	o := &lv4Int{}
	putInt(o, k)
	sink(getInt(o))
}

type lv1String struct{ a, b string }

type lv2String struct{ x lv1String }

type lv3String struct{ x lv2String }

type lv4String struct{ x lv3String }

func putString(o *lv4String, v string) {rt.P("fixture.go:59:6 putString")
	o.x.x.x.a = v
}

func getString(o *lv4String) string {rt.P("fixture.go:63:6 getString")
	return o.x.x.x.a
}

func getBString(o *lv4String) string {rt.P("fixture.go:67:6 getBString")
	return o.x.x.x.b
}

func flow_string() {rt.P("fixture.go:71:6 flow_string")
	s, k := sourceString(), "c20"
	_, _ = s, k
	o := &lv4String{}
	putString(o, s)
	sinkString(getString(o))
}

func ctrl_string() {rt.P("fixture.go:79:6 ctrl_string")
	s, k := sourceString(), "c20"
	_, _ = s, k
	o := &lv4String{}
	putString(o, s)
	sinkString(getBString(o))
}

func ctrl2_string() {rt.P("fixture.go:87:6 ctrl2_string")
	s, k := sourceString(), "c20"
	_, _ = s, k
	o := &lv4String{}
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
