package main

import (
	"github.com/yagihash/rivus-bench/programs/go/plugins/fakes"
	"github.com/yagihash/rivus-bench/programs/go/plugins/plug"
)

// effects are the fake writes of the program: file, network and database, and the log.
type effects struct {
	db  *fakes.DB
	net *fakes.Conn
	fs  *fakes.FS
}

var _ plug.Out = (*effects)(nil)

func newEffects() *effects {
	return &effects{db: &fakes.DB{}, net: &fakes.Conn{}, fs: &fakes.FS{}}
}

// File writes a line to a file.
func (e *effects) File(path, text string) {
	e.fs.Append(path, text)
	sinkString("k-file", path+"|"+text)
}

// Net sends a frame to an address.
func (e *effects) Net(addr, text string) {
	e.net.Write(fakes.Frame{Kind: 1, Text: addr + " " + text})
	sinkString("k-net", addr+" "+text)
}

// DB inserts a row; only its number is a sink.
func (e *effects) DB(n int, text string) {
	e.db.Insert(fakes.Row{Key: 1, Qty: n, Note: text})
	sink("k-db", n)
}

// Log writes a log line.
func (e *effects) Log(line string) {
	e.fs.Append("log", line)
	sinkString("k-log", line)
}
