package main

import rt "github.com/yagihash/rivus-bench/harness/rt/go"

// lookup--fifo: for each type a flow function and its control, which differs from it in one line.

type fifoInt struct {
	in  []int
	pos int
}

func (c *fifoInt) push(v int) {rt.P("fixture.go:12:19 fifoInt.push")
	c.in = append(c.in, v)
}

func (c *fifoInt) pop() int {rt.P("fixture.go:16:19 fifoInt.pop")
	v := c.in[c.pos]
	c.pos++
	return v
}

func flow_int() {rt.P("fixture.go:22:6 flow_int")
	c := &fifoInt{}
	c.push(source())
	c.push(20)
	a := c.pop()
	b := c.pop()
	_, _ = a, b
	sink(a)
}

func ctrl_int() {rt.P("fixture.go:32:6 ctrl_int")
	c := &fifoInt{}
	c.push(source())
	c.push(20)
	a := c.pop()
	b := c.pop()
	_, _ = a, b
	sink(b)
}

type fifoString struct {
	in  []string
	pos int
}

func (c *fifoString) push(v string) {rt.P("fixture.go:47:22 fifoString.push")
	c.in = append(c.in, v)
}

func (c *fifoString) pop() string {rt.P("fixture.go:51:22 fifoString.pop")
	v := c.in[c.pos]
	c.pos++
	return v
}

func flow_string() {rt.P("fixture.go:57:6 flow_string")
	c := &fifoString{}
	c.push(sourceString())
	c.push("c20")
	a := c.pop()
	b := c.pop()
	_, _ = a, b
	sinkString(a)
}

func ctrl_string() {rt.P("fixture.go:67:6 ctrl_string")
	c := &fifoString{}
	c.push(sourceString())
	c.push("c20")
	a := c.pop()
	b := c.pop()
	_, _ = a, b
	sinkString(b)
}

var flowVariants = map[string]func(){
	"flow_int": flow_int,
	"ctrl_int": ctrl_int,
	"flow_string": flow_string,
	"ctrl_string": ctrl_string,
}
