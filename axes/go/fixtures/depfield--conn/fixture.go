package main

import (
	"example.invalid/rbstoredep/conn"

	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

// depfield--conn: for each type a flow function and two controls, each of which differs from it in one line.

func flow_int() {rt.P("fixture.go:11:6 flow_int")
	s, k := source(), 20
	c := conn.OpenInt(conn.ConfigInt{Net: conn.NetInt{Addr: s, Name: k}})
	c2 := conn.OpenInt(conn.ConfigInt{Net: conn.NetInt{Addr: k, Name: k}})
	c.Prepare()
	c2.Prepare()
	sink(c.Addr())
}

func ctrl_int() {rt.P("fixture.go:20:6 ctrl_int")
	s, k := source(), 20
	c := conn.OpenInt(conn.ConfigInt{Net: conn.NetInt{Addr: k, Name: s}})
	c2 := conn.OpenInt(conn.ConfigInt{Net: conn.NetInt{Addr: k, Name: k}})
	c.Prepare()
	c2.Prepare()
	sink(c.Addr())
}

func ctrl2_int() {rt.P("fixture.go:29:6 ctrl2_int")
	s, k := source(), 20
	c := conn.OpenInt(conn.ConfigInt{Net: conn.NetInt{Addr: s, Name: k}})
	c2 := conn.OpenInt(conn.ConfigInt{Net: conn.NetInt{Addr: k, Name: k}})
	c.Prepare()
	c2.Prepare()
	sink(c2.Addr())
}

func flow_string() {rt.P("fixture.go:38:6 flow_string")
	s, k := sourceString(), "c20"
	c := conn.OpenString(conn.ConfigString{Net: conn.NetString{Addr: s, Name: k}})
	c2 := conn.OpenString(conn.ConfigString{Net: conn.NetString{Addr: k, Name: k}})
	c.Prepare()
	c2.Prepare()
	sinkString(c.Addr())
}

func ctrl_string() {rt.P("fixture.go:47:6 ctrl_string")
	s, k := sourceString(), "c20"
	c := conn.OpenString(conn.ConfigString{Net: conn.NetString{Addr: k, Name: s}})
	c2 := conn.OpenString(conn.ConfigString{Net: conn.NetString{Addr: k, Name: k}})
	c.Prepare()
	c2.Prepare()
	sinkString(c.Addr())
}

func ctrl2_string() {rt.P("fixture.go:56:6 ctrl2_string")
	s, k := sourceString(), "c20"
	c := conn.OpenString(conn.ConfigString{Net: conn.NetString{Addr: s, Name: k}})
	c2 := conn.OpenString(conn.ConfigString{Net: conn.NetString{Addr: k, Name: k}})
	c.Prepare()
	c2.Prepare()
	sinkString(c2.Addr())
}

var flowVariants = map[string]func(){
	"flow_int": flow_int,
	"ctrl_int": ctrl_int,
	"ctrl2_int": ctrl2_int,
	"flow_string": flow_string,
	"ctrl_string": ctrl_string,
	"ctrl2_string": ctrl2_string,
}
