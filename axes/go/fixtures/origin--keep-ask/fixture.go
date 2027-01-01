package main

import rt "github.com/yagihash/rivus-bench/harness/rt/go"

// origin--keep-ask: for each type a flow function and two controls, each of which differs from it in one line.

type DeskInt struct{ m map[string]chan int }

func (q *DeskInt) ask(key string) chan int {rt.P("fixture.go:9:19 DeskInt.ask")
	c := make(chan int, 1)
	q.m[key] = c
	return c
}

func (q *DeskInt) reply(key string, v int) {rt.P("fixture.go:15:19 DeskInt.reply")
	q.m[key] <- v
}

func flow_int() {rt.P("fixture.go:19:6 flow_int")
	q := &DeskInt{m: map[string]chan int{}}
	c := q.ask("a")
	c2 := q.ask("b")
	s, k := source(), 20
	_, _, _, _ = c, c2, s, k
	q.reply("a", s)
	q.reply("b", k)
	sink(<-c)
}

func ctrl_int() {rt.P("fixture.go:30:6 ctrl_int")
	q := &DeskInt{m: map[string]chan int{}}
	c := q.ask("a")
	c2 := q.ask("b")
	s, k := source(), 20
	_, _, _, _ = c, c2, s, k
	q.reply("a", s)
	q.reply("b", k)
	sink(<-c2)
}

func ctrl2_int() {rt.P("fixture.go:41:6 ctrl2_int")
	q := &DeskInt{m: map[string]chan int{}}
	c := q.ask("a")
	c2 := q.ask("b")
	s, k := source(), 20
	_, _, _, _ = c, c2, s, k
	q.reply("a", k)
	q.reply("b", k)
	sink(<-c)
}

type DeskString struct{ m map[string]chan string }

func (q *DeskString) ask(key string) chan string {rt.P("fixture.go:54:22 DeskString.ask")
	c := make(chan string, 1)
	q.m[key] = c
	return c
}

func (q *DeskString) reply(key string, v string) {rt.P("fixture.go:60:22 DeskString.reply")
	q.m[key] <- v
}

func flow_string() {rt.P("fixture.go:64:6 flow_string")
	q := &DeskString{m: map[string]chan string{}}
	c := q.ask("a")
	c2 := q.ask("b")
	s, k := sourceString(), "c20"
	_, _, _, _ = c, c2, s, k
	q.reply("a", s)
	q.reply("b", k)
	sinkString(<-c)
}

func ctrl_string() {rt.P("fixture.go:75:6 ctrl_string")
	q := &DeskString{m: map[string]chan string{}}
	c := q.ask("a")
	c2 := q.ask("b")
	s, k := sourceString(), "c20"
	_, _, _, _ = c, c2, s, k
	q.reply("a", s)
	q.reply("b", k)
	sinkString(<-c2)
}

func ctrl2_string() {rt.P("fixture.go:86:6 ctrl2_string")
	q := &DeskString{m: map[string]chan string{}}
	c := q.ask("a")
	c2 := q.ask("b")
	s, k := sourceString(), "c20"
	_, _, _, _ = c, c2, s, k
	q.reply("a", k)
	q.reply("b", k)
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
