package subs

import "github.com/yagihash/rivus-bench/programs/go/eventbus/bus"

// Out is where the subscribers put what they did: the entry gives it the fake writes.
type Out interface {
	Audit(ev bus.Event)
	Reject(topic string)
}

// Auditor writes an audit row for each event it gets, unless the number of the event is above its cap.
type Auditor struct {
	Out Out
	Cap int
}

// Handle audits the event, or rejects it.
func (a *Auditor) Handle(ev bus.Event) {
	if ev.N > a.Cap {
		a.Out.Reject(ev.Topic)
		return
	}
	a.Out.Audit(ev)
}

// LastSeen keeps the text of the last event it got.
type LastSeen struct {
	Val string
}

// Handle stores the text.
func (s *LastSeen) Handle(ev bus.Event) {
	s.Val = ev.Text
}

// Result is the text of the last event.
func (s *LastSeen) Result() string {
	return s.Val
}

// Redact hides a text: what it returns does not depend on the text, except that an empty one stays empty.
func Redact(s string) string {
	if s == "" {
		return ""
	}
	return "***"
}
