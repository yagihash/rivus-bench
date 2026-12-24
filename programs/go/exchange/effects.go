package main

import (
	"github.com/yagihash/rivus-bench/programs/go/exchange/book"
	"github.com/yagihash/rivus-bench/programs/go/exchange/fakes"
	"github.com/yagihash/rivus-bench/programs/go/exchange/wire"
)

// effects are the fake writes of the gateway: the replies go over the network, the blotter into the database, and
// the audit trail and the exposure report into files.
type effects struct {
	conn *fakes.Conn
	fs   *fakes.FS
	db   *fakes.DB
}

func newEffects() *effects {
	return &effects{conn: &fakes.Conn{}, fs: &fakes.FS{}, db: &fakes.DB{}}
}

func (e *effects) Send(frame []byte) {
	e.conn.Write(fakes.Frame{Text: string(frame)})
}

func (e *effects) Blot(o *book.Order) {
	e.db.Insert(fakes.Row{Key: o.ID, Name: o.Account, Qty: o.Qty, Note: o.Note})
	sinkString("k-blot", o.Note)
}

func (e *effects) Audit(line string) {
	e.fs.Append("audit.log", line)
	sinkString("k-audit", line)
}

func (e *effects) Exposure(line string) {
	e.fs.Append("exposure.txt", line)
	sinkString("k-expo", line)
}

// receive is the member's end of the connection: it reads the replies and shows each on the screen.
func receive(e *effects) {
	var stream wire.Reframer
	for _, sent := range e.conn.Sent() {
		for _, f := range stream.Feed([]byte(sent.Text)) {
			show(f)
		}
	}
}

func show(f wire.Frame) {
	switch f.Type {
	case wire.TAck:
		m, _ := wire.ParseAck(f.Body)
		sinkString("k-ack-ref", m.Ref)
		sink("k-ack-qty", m.Qty)
		sink("k-ack-px", m.Price)
	case wire.TReject:
		m, _ := wire.ParseReject(f.Body)
		sinkString("k-rej", m.Ref+" "+m.Text)
	case wire.TLevel:
		m, _ := wire.ParseLevel(f.Body)
		sink("k-lvl-px", m.Price)
		sink("k-lvl-qty", m.Qty)
	}
}
