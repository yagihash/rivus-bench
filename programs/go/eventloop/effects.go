package main

import (
	"strconv"

	"github.com/yagihash/rivus-bench/programs/go/eventloop/fakes"
	"github.com/yagihash/rivus-bench/programs/go/eventloop/handler"
	"github.com/yagihash/rivus-bench/programs/go/eventloop/queue"
)

// effects are the fake writes of the loop: it is the Out of the handlers.
type effects struct {
	out     *fakes.Conn
	fs      *fakes.FS
	rejects int
	misses  int
}

var _ handler.Out = (*effects)(nil)

// Num writes a number to the outbox and to the sink of its tag.
func (e *effects) Num(tag string, n int) {
	e.out.Write(fakes.Frame{Kind: 1, N: n, Text: tag})
	switch tag {
	case "count":
		sink("k-count", n)
	case "total":
		sink("k-total", n)
	case "prev":
		sink("k-prev", n)
	}
}

// Text writes a text to the outbox and to the sink of its tag.
func (e *effects) Text(tag, s string) {
	e.out.Write(fakes.Frame{Kind: 2, Text: tag + ":" + s})
	if tag == "last" {
		sinkString("k-last", s)
	}
}

// logLine appends a line to the log file.
func (e *effects) logLine(s string) {
	e.fs.Append("log", s)
	sinkString("k-log", s)
}

func (e *effects) reject(ev queue.Event) {
	e.rejects++
	e.out.Write(fakes.Frame{Kind: 3, N: ev.N})
}

func (e *effects) miss(ev queue.Event) {
	e.misses++
	e.out.Write(fakes.Frame{Kind: 4, Text: ev.Name})
}

// close writes the summary of the loop, last of all (the entry defers it).
func (e *effects) close(st *handler.Stats) {
	line := "n=" + strconv.Itoa(st.Count) + " rej=" + strconv.Itoa(e.rejects) + " miss=" + strconv.Itoa(e.misses) + " last=" + st.Last
	e.fs.Append("log", line)
	sinkString("k-sum", line)
}
