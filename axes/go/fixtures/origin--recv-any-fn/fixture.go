package main

import rt "github.com/yagihash/rivus-bench/harness/rt/go"

// origin--recv-any-fn: for each type a flow function and two controls, each of which differs from it in one line.

type objInt struct{ a int }

func recvInt(c chan any) any {rt.P("fixture.go:9:6 recvInt")
	return <-c
}

func flow_int() {rt.P("fixture.go:13:6 flow_int")
	o := &objInt{a: 30}
	o2 := &objInt{a: 30}
	s, k := source(), 20
	_, _, _ = o2, s, k
	c := make(chan any, 1)
	r := make(chan bool)
	go func() {rt.P("fixture.go:20:5 func-lit")
		c <- o
		close(r)
	}()
	<-r
	recvInt(c).(*objInt).a = s
	sink(o.a)
}

func ctrl_int() {rt.P("fixture.go:29:6 ctrl_int")
	o := &objInt{a: 30}
	o2 := &objInt{a: 30}
	s, k := source(), 20
	_, _, _ = o2, s, k
	c := make(chan any, 1)
	r := make(chan bool)
	go func() {rt.P("fixture.go:36:5 func-lit")
		c <- o
		close(r)
	}()
	<-r
	recvInt(c).(*objInt).a = s
	sink(o2.a)
}

func ctrl2_int() {rt.P("fixture.go:45:6 ctrl2_int")
	o := &objInt{a: 30}
	o2 := &objInt{a: 30}
	s, k := source(), 20
	_, _, _ = o2, s, k
	c := make(chan any, 1)
	r := make(chan bool)
	go func() {rt.P("fixture.go:52:5 func-lit")
		c <- o
		close(r)
	}()
	<-r
	recvInt(c).(*objInt).a = k
	sink(o.a)
}

type objString struct{ a string }

func recvString(c chan any) any {rt.P("fixture.go:63:6 recvString")
	return <-c
}

func flow_string() {rt.P("fixture.go:67:6 flow_string")
	o := &objString{a: "c30"}
	o2 := &objString{a: "c30"}
	s, k := sourceString(), "c20"
	_, _, _ = o2, s, k
	c := make(chan any, 1)
	r := make(chan bool)
	go func() {rt.P("fixture.go:74:5 func-lit")
		c <- o
		close(r)
	}()
	<-r
	recvString(c).(*objString).a = s
	sinkString(o.a)
}

func ctrl_string() {rt.P("fixture.go:83:6 ctrl_string")
	o := &objString{a: "c30"}
	o2 := &objString{a: "c30"}
	s, k := sourceString(), "c20"
	_, _, _ = o2, s, k
	c := make(chan any, 1)
	r := make(chan bool)
	go func() {rt.P("fixture.go:90:5 func-lit")
		c <- o
		close(r)
	}()
	<-r
	recvString(c).(*objString).a = s
	sinkString(o2.a)
}

func ctrl2_string() {rt.P("fixture.go:99:6 ctrl2_string")
	o := &objString{a: "c30"}
	o2 := &objString{a: "c30"}
	s, k := sourceString(), "c20"
	_, _, _ = o2, s, k
	c := make(chan any, 1)
	r := make(chan bool)
	go func() {rt.P("fixture.go:106:5 func-lit")
		c <- o
		close(r)
	}()
	<-r
	recvString(c).(*objString).a = k
	sinkString(o.a)
}

var flowVariants = map[string]func(){
	"flow_int": flow_int,
	"ctrl_int": ctrl_int,
	"ctrl2_int": ctrl2_int,
	"flow_string": flow_string,
	"ctrl_string": ctrl_string,
	"ctrl2_string": ctrl2_string,
}
