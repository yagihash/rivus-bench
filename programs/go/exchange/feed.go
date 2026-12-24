package main

import (
	"github.com/yagihash/rivus-bench/programs/go/exchange/fakes"
	"github.com/yagihash/rivus-bench/programs/go/exchange/gateway"
	"github.com/yagihash/rivus-bench/programs/go/exchange/wire"
)

// input is what the members type in: its fields are the sources.
type input struct {
	Account  string
	Account2 string
	Owner    string
	Symbol   string
	Ref      string
	Ref2     string
	Note     string
	Note2    string
	Qty      int
	Qty2     int
	Price    int
	Price2   int
	Day      string
}

func typed() input {
	return input{
		Account:  sourceString("s-acct"),
		Account2: sourceString("s-acct2"),
		Owner:    sourceString("s-owner"),
		Symbol:   sourceString("s-sym"),
		Ref:      sourceString("s-ref"),
		Ref2:     sourceString("s-ref2"),
		Note:     sourceString("s-note"),
		Note2:    sourceString("s-note2"),
		Qty:      source("s-qty"),
		Qty2:     source("s-qty2"),
		Price:    source("s-px"),
		Price2:   source("s-px2"),
		Day:      sourceString("s-wday"),
	}
}

// send writes the messages as one byte stream, cut into chunks of the given size.
func send(size int, messages ...wire.Message) *fakes.Conn {
	var stream []byte
	for _, m := range messages {
		stream = append(stream, m.Encode()...)
	}
	c := &fakes.Conn{}
	for len(stream) > size {
		c.Push(fakes.Frame{Text: string(stream[:size])})
		stream = stream[size:]
	}
	c.Push(fakes.Frame{Text: string(stream)})
	return c
}

// serve hands the chunks of the connection to the gateway.
func serve(g *gateway.Gateway, c *fakes.Conn) {
	for f := c.Read(); f.Kind >= 0 && f.Text != ""; f = c.Read() {
		g.Receive([]byte(f.Text))
	}
}
