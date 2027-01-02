package main

import rt "github.com/yagihash/rivus-bench/harness/rt/go"

// origin--begin-chain: for each type a flow function and two controls, each of which differs from it in one line.

type DBInt struct{ log int }

type TxInt struct{ d *DBInt }

func (d *DBInt) Begin() *TxInt {rt.P("fixture.go:11:17 DBInt.Begin")
	return &TxInt{d: d}
}

func (x *TxInt) Exec(v int) {rt.P("fixture.go:15:17 TxInt.Exec")
	x.d.log = v
}

func flow_int() {rt.P("fixture.go:19:6 flow_int")
	d := &DBInt{log: 30}
	d2 := &DBInt{log: 30}
	s, k := source(), 20
	_, _, _ = d2, s, k
	(d.Begin()).Exec(s)
	sink(d.log)
}

func ctrl_int() {rt.P("fixture.go:28:6 ctrl_int")
	d := &DBInt{log: 30}
	d2 := &DBInt{log: 30}
	s, k := source(), 20
	_, _, _ = d2, s, k
	(d.Begin()).Exec(s)
	sink(d2.log)
}

func ctrl2_int() {rt.P("fixture.go:37:6 ctrl2_int")
	d := &DBInt{log: 30}
	d2 := &DBInt{log: 30}
	s, k := source(), 20
	_, _, _ = d2, s, k
	(d.Begin()).Exec(k)
	sink(d.log)
}

type DBString struct{ log string }

type TxString struct{ d *DBString }

func (d *DBString) Begin() *TxString {rt.P("fixture.go:50:20 DBString.Begin")
	return &TxString{d: d}
}

func (x *TxString) Exec(v string) {rt.P("fixture.go:54:20 TxString.Exec")
	x.d.log = v
}

func flow_string() {rt.P("fixture.go:58:6 flow_string")
	d := &DBString{log: "c30"}
	d2 := &DBString{log: "c30"}
	s, k := sourceString(), "c20"
	_, _, _ = d2, s, k
	(d.Begin()).Exec(s)
	sinkString(d.log)
}

func ctrl_string() {rt.P("fixture.go:67:6 ctrl_string")
	d := &DBString{log: "c30"}
	d2 := &DBString{log: "c30"}
	s, k := sourceString(), "c20"
	_, _, _ = d2, s, k
	(d.Begin()).Exec(s)
	sinkString(d2.log)
}

func ctrl2_string() {rt.P("fixture.go:76:6 ctrl2_string")
	d := &DBString{log: "c30"}
	d2 := &DBString{log: "c30"}
	s, k := sourceString(), "c20"
	_, _, _ = d2, s, k
	(d.Begin()).Exec(k)
	sinkString(d.log)
}

var flowVariants = map[string]func(){
	"flow_int": flow_int,
	"ctrl_int": ctrl_int,
	"ctrl2_int": ctrl2_int,
	"flow_string": flow_string,
	"ctrl_string": ctrl_string,
	"ctrl2_string": ctrl2_string,
}
