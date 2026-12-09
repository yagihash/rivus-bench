package main

import (
	"strconv"

	"github.com/yagihash/rivus-bench/programs/go/eventbus/bus"
	"github.com/yagihash/rivus-bench/programs/go/eventbus/subs"
)

// The events of a day. Each has a source in its payload; the ghost one is for a topic that nobody subscribed to.
func order() bus.Event {
	return bus.Event{Topic: "order", N: source("s-amt")}
}

func login() bus.Event {
	return bus.Event{Topic: "login", Text: sourceString("s-user")}
}

func note() bus.Event {
	return bus.Event{Topic: "note", Text: sourceString("s-note")}
}

func ghost() bus.Event {
	return bus.Event{Topic: sourceString("s-topic"), Text: "?"}
}

// run wires the subscribers, starts the producer of evs, and drains the events through the bus in the caller. A second LastSeen
// listens to the logins only and nobody reads it.
func run(evs []bus.Event, limit int) {
	e := newEffects()
	b := &bus.Bus{}
	aud := &subs.Auditor{Out: e, Cap: limit}
	seen, shadow := &subs.LastSeen{}, &subs.LastSeen{}
	count := bus.Func(func(ev bus.Event) {
		e.Publish(ev.Topic + ":" + strconv.Itoa(ev.N) + "/" + ev.Text)
	})
	var noteSub bus.Subscriber = seen
	if d() {
		noteSub = bus.Func(func(ev bus.Event) {
			ev.Text = subs.Redact(ev.Text)
			seen.Handle(ev)
		})
	}
	b.Subscribe("order", aud)
	b.Subscribe("order", count)
	b.Subscribe("login", aud)
	b.Subscribe("login", count)
	b.Subscribe("login", shadow)
	b.Subscribe("note", noteSub)
	b.Subscribe("note", bus.Func(func(ev bus.Event) {
		e.Publish("note:" + subs.Redact(ev.Text))
	}))
	ch, up := make(chan bus.Event), make(chan struct{})
	go bus.Publish(ch, up, evs)
	<-up
	bus.Drain(b, ch, e.deadLetter)
	e.finish()
	last := seen.Result()
	e.Last(last)
}

// busRun is a day with an order, a login, a note and a ghost event; the cap is out of reach.
func busRun() {
	run([]bus.Event{order(), login(), note(), ghost()}, 5000)
}

// busCap is a day with two orders and a note, under a cap that is read.
func busCap() {
	run([]bus.Event{order(), {Topic: "order", N: 30}, note()}, source("s-cap"))
}

// busNote is a day with a login and a note that a later note replaces.
func busNote() {
	run([]bus.Event{login(), note(), {Topic: "note", Text: "bye"}}, 5000)
}
