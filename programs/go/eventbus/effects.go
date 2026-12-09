package main

import (
	"strconv"
	"sync"

	"github.com/yagihash/rivus-bench/programs/go/eventbus/bus"
	"github.com/yagihash/rivus-bench/programs/go/eventbus/fakes"
	"github.com/yagihash/rivus-bench/programs/go/eventbus/subs"
)

// effects are the fake writes of the program. The dead-letter file has one writer, a goroutine: a line goes to it on a channel,
// and the sender waits on a second channel until the line is written.
type effects struct {
	db      *fakes.DB
	net     *fakes.Conn
	fs      *fakes.FS
	dl      chan string
	ack     chan struct{}
	ready   chan struct{}
	wg      sync.WaitGroup
	rejects int
}

var _ subs.Out = (*effects)(nil)

// newEffects starts the writer of the dead-letter file and waits until it is up.
func newEffects() *effects {
	e := &effects{db: &fakes.DB{}, net: &fakes.Conn{}, fs: &fakes.FS{}, dl: make(chan string), ack: make(chan struct{}), ready: make(chan struct{})}
	e.wg.Add(1)
	go e.writeDead()
	<-e.ready
	return e
}

func (e *effects) writeDead() {
	close(e.ready)
	for line := range e.dl {
		e.fs.Append("dead", line)
		sinkString("k-dead", line)
		e.ack <- struct{}{}
	}
	e.wg.Done()
}

// Audit writes the audit row of an event.
func (e *effects) Audit(ev bus.Event) {
	e.db.Insert(fakes.Row{Key: len(ev.Topic), Name: ev.Topic, Qty: ev.N, Note: ev.Text})
	sinkString("k-audit", strconv.Itoa(ev.N)+"|"+ev.Text)
}

// Reject sends the event of a topic that was over the cap to the dead letters.
func (e *effects) Reject(topic string) {
	e.rejects++
	e.deadLetter(bus.Event{Topic: "over", Text: topic})
}

// Publish sends a metric line.
func (e *effects) Publish(line string) {
	e.net.Write(fakes.Frame{Kind: 1, Text: line})
	sinkString("k-metric", line)
}

// deadLetter writes an event that nobody took to the file, through its writer, and counts it in the metrics.
func (e *effects) deadLetter(ev bus.Event) {
	e.dl <- ev.Topic + "|" + ev.Text
	<-e.ack
	e.Publish("dead:" + ev.Topic)
}

// Last writes the last text that was seen, to the summary.
func (e *effects) Last(s string) {
	e.fs.WriteFile("last", s)
	sinkString("k-last", s)
}

// finish closes the dead-letter channel and waits for the writer.
func (e *effects) finish() {
	close(e.dl)
	e.wg.Wait()
}
