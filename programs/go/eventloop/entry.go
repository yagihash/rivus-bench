package main

import (
	"github.com/yagihash/rivus-bench/programs/go/eventloop/fakes"
	"github.com/yagihash/rivus-bench/programs/go/eventloop/handler"
	"github.com/yagihash/rivus-bench/programs/go/eventloop/mw"
	"github.com/yagihash/rivus-bench/programs/go/eventloop/queue"
)

// world is what every run finds: a file with the last state line, and the number to start counting from.
func world() (*fakes.FS, int) {
	fs := &fakes.FS{}
	fs.WriteFile("state", sourceString("e-line"))
	return fs, source("e-base")
}

// loop is the entry of a run: it builds the handlers from the state, wraps them, and runs the queue c through the table.
func loop(c *fakes.Conn, fs *fakes.FS, base, limit int) {
	st := &handler.Stats{Total: base, Last: fs.ReadAll("state")}
	e := &effects{out: &fakes.Conn{}, fs: fs}
	defer e.close(st)
	var out handler.Out = e
	adder := &handler.Adder{St: st, Out: out}
	noter := &handler.Noter{St: st, Out: out}
	note := mw.Handler(noter.Handle)
	if d() {
		note = handler.Quiet{St: st}.Handle
	}
	adds := []mw.Middleware{mw.Limit(limit, e.reject)}
	if d() {
		adds = append(adds, mw.Log(e.logLine))
	}
	table := mw.Table{
		{Name: "add", H: mw.Chain(adder.Handle, adds...)},
		{Name: "note", H: mw.Chain(note, mw.Trim())},
		{Name: "reset", H: handler.Reset(st)},
	}
	mw.Run(queue.New(c), table, 4, e.miss)
}

func events(fr ...fakes.Frame) *fakes.Conn {
	c := &fakes.Conn{}
	for _, f := range fr {
		c.Push(f)
	}
	return c
}

// evRun is a run with two adds and a note between them (the message has blanks around it), and an event that nobody handles.
func evRun() {
	fs, base := world()
	loop(events(
		fakes.Frame{Kind: 1, N: source("e-n1")},
		fakes.Frame{Kind: 2, Text: " " + sourceString("e-msg") + " "},
		fakes.Frame{Kind: 1, N: source("e-n2")},
		fakes.Frame{Kind: 4},
	), fs, base, 2000)
}

// evIdle is a run that resets first, adds one number and has no note.
func evIdle() {
	fs, base := world()
	loop(events(fakes.Frame{Kind: 3}, fakes.Frame{Kind: 1, N: 3}, fakes.Frame{Kind: 4}), fs, base, 2000)
}

// evLim is a run whose limit is read: two adds of fixed numbers meet it.
func evLim() {
	fs, base := world()
	loop(events(fakes.Frame{Kind: 1, N: 7}, fakes.Frame{Kind: 1, N: 8}), fs, base, source("e-limit"))
}
