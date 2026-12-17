package main

import (
	"strconv"

	"github.com/yagihash/rivus-bench/programs/go/router/fakes"
	"github.com/yagihash/rivus-bench/programs/go/router/mw"
)

// effects are the fake writes of the program: the access and error logs (files), the metrics (database) and the response (network).
type effects struct {
	db  *fakes.DB
	net *fakes.Conn
	fs  *fakes.FS
}

var _ mw.Out = (*effects)(nil)

func newEffects() *effects {
	return &effects{db: &fakes.DB{}, net: &fakes.Conn{}, fs: &fakes.FS{}}
}

func (e *effects) Log(line string) {
	e.fs.Append("access", line)
	sinkString("k-log", line)
}

func (e *effects) Metric(n int) {
	e.db.Insert(fakes.Row{Key: 1, Qty: n})
	sink("k-met", n)
}

func (e *effects) Err(text string) {
	e.fs.Append("errors", text)
	sinkString("k-err", text)
}

// Respond writes the response to the client.
func (e *effects) Respond(r mw.Resp) {
	e.net.Write(fakes.Frame{Kind: r.Status, Text: r.Text})
	sinkString("k-resp", strconv.Itoa(r.Status)+" "+r.Text)
}

// Tab reports what a table handler wrote.
func (e *effects) Tab(text string) {
	e.fs.Append("table", text)
	sinkString("k-tab", text)
}
