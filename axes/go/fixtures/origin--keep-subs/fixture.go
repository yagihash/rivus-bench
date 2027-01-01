package main

import rt "github.com/yagihash/rivus-bench/harness/rt/go"

// origin--keep-subs: for each type a flow function and two controls, each of which differs from it in one line.

type BusInt struct{ subs []chan int }

func (b *BusInt) subscribe() chan int {rt.P("fixture.go:9:18 BusInt.subscribe")
	c := make(chan int, 1)
	b.subs = append(b.subs, c)
	return c
}

func (b *BusInt) publish(v int) {rt.P("fixture.go:15:18 BusInt.publish")
	for _, c := range b.subs {
		c <- v
	}
}

func flow_int() {rt.P("fixture.go:21:6 flow_int")
	b, b2 := &BusInt{}, &BusInt{}
	c := b.subscribe()
	c2 := b2.subscribe()
	s, k := source(), 20
	_, _, _, _ = c, c2, s, k
	b.publish(s)
	b2.publish(k)
	sink(<-c)
}

func ctrl_int() {rt.P("fixture.go:32:6 ctrl_int")
	b, b2 := &BusInt{}, &BusInt{}
	c := b.subscribe()
	c2 := b2.subscribe()
	s, k := source(), 20
	_, _, _, _ = c, c2, s, k
	b.publish(s)
	b2.publish(k)
	sink(<-c2)
}

func ctrl2_int() {rt.P("fixture.go:43:6 ctrl2_int")
	b, b2 := &BusInt{}, &BusInt{}
	c := b.subscribe()
	c2 := b2.subscribe()
	s, k := source(), 20
	_, _, _, _ = c, c2, s, k
	b.publish(k)
	b2.publish(k)
	sink(<-c)
}

type BusString struct{ subs []chan string }

func (b *BusString) subscribe() chan string {rt.P("fixture.go:56:21 BusString.subscribe")
	c := make(chan string, 1)
	b.subs = append(b.subs, c)
	return c
}

func (b *BusString) publish(v string) {rt.P("fixture.go:62:21 BusString.publish")
	for _, c := range b.subs {
		c <- v
	}
}

func flow_string() {rt.P("fixture.go:68:6 flow_string")
	b, b2 := &BusString{}, &BusString{}
	c := b.subscribe()
	c2 := b2.subscribe()
	s, k := sourceString(), "c20"
	_, _, _, _ = c, c2, s, k
	b.publish(s)
	b2.publish(k)
	sinkString(<-c)
}

func ctrl_string() {rt.P("fixture.go:79:6 ctrl_string")
	b, b2 := &BusString{}, &BusString{}
	c := b.subscribe()
	c2 := b2.subscribe()
	s, k := sourceString(), "c20"
	_, _, _, _ = c, c2, s, k
	b.publish(s)
	b2.publish(k)
	sinkString(<-c2)
}

func ctrl2_string() {rt.P("fixture.go:90:6 ctrl2_string")
	b, b2 := &BusString{}, &BusString{}
	c := b.subscribe()
	c2 := b2.subscribe()
	s, k := sourceString(), "c20"
	_, _, _, _ = c, c2, s, k
	b.publish(k)
	b2.publish(k)
	sinkString(<-c)
}

var flowVariants = map[string]func(){
	"flow_int": flow_int,
	"ctrl_int": ctrl_int,
	"ctrl2_int": ctrl2_int,
	"flow_string": flow_string,
	"ctrl_string": ctrl_string,
	"ctrl2_string": ctrl2_string,
}
