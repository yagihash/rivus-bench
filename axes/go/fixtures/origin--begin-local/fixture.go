package main

import rt "github.com/yagihash/rivus-bench/harness/rt/go"

// origin--begin-local: for each type a flow function and two controls, each of which differs from it in one line.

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
	tx := d.Begin()
	tx.Exec(s)
	sink(d.log)
}

func ctrl_int() {rt.P("fixture.go:29:6 ctrl_int")
	d := &DBInt{log: 30}
	d2 := &DBInt{log: 30}
	s, k := source(), 20
	_, _, _ = d2, s, k
	tx := d.Begin()
	tx.Exec(s)
	sink(d2.log)
}

func ctrl2_int() {rt.P("fixture.go:39:6 ctrl2_int")
	d := &DBInt{log: 30}
	d2 := &DBInt{log: 30}
	s, k := source(), 20
	_, _, _ = d2, s, k
	tx := d.Begin()
	tx.Exec(k)
	sink(d.log)
}

type DBString struct{ log string }

type TxString struct{ d *DBString }

func (d *DBString) Begin() *TxString {rt.P("fixture.go:53:20 DBString.Begin")
	return &TxString{d: d}
}

func (x *TxString) Exec(v string) {rt.P("fixture.go:57:20 TxString.Exec")
	x.d.log = v
}

func flow_string() {rt.P("fixture.go:61:6 flow_string")
	d := &DBString{log: "c30"}
	d2 := &DBString{log: "c30"}
	s, k := sourceString(), "c20"
	_, _, _ = d2, s, k
	tx := d.Begin()
	tx.Exec(s)
	sinkString(d.log)
}

func ctrl_string() {rt.P("fixture.go:71:6 ctrl_string")
	d := &DBString{log: "c30"}
	d2 := &DBString{log: "c30"}
	s, k := sourceString(), "c20"
	_, _, _ = d2, s, k
	tx := d.Begin()
	tx.Exec(s)
	sinkString(d2.log)
}

func ctrl2_string() {rt.P("fixture.go:81:6 ctrl2_string")
	d := &DBString{log: "c30"}
	d2 := &DBString{log: "c30"}
	s, k := sourceString(), "c20"
	_, _, _ = d2, s, k
	tx := d.Begin()
	tx.Exec(k)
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
