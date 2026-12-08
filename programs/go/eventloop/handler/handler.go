package handler

import "github.com/yagihash/rivus-bench/programs/go/eventloop/queue"

// Out is where the handlers put what they did: the entry gives it the fake writes.
type Out interface {
	Num(tag string, n int)
	Text(tag, s string)
}

// Stats is the state that the handlers share.
type Stats struct {
	Count int
	Total int
	Last  string
	Hist  []int
}

// Adder counts the add events and sums their numbers.
type Adder struct {
	St  *Stats
	Out Out
}

// Handle adds the number of the event to the total, and gives the count, the total and the number before this one to the output.
func (a *Adder) Handle(ev queue.Event) {
	a.St.Count++
	a.St.Total += ev.N
	a.St.Hist = append(a.St.Hist, ev.N)
	a.Out.Num("count", a.St.Count)
	a.Out.Num("total", a.St.Total)
	if n := len(a.St.Hist); n >= 2 {
		a.Out.Num("prev", a.St.Hist[n-2])
	}
}

// Noter keeps the message of the last note event and tells the output.
type Noter struct {
	St  *Stats
	Out Out
}

// Handle stores the message.
func (n *Noter) Handle(ev queue.Event) {
	n.St.Last = ev.Msg
	n.Out.Text("last", n.St.Last)
}

// Quiet keeps the message of the last note event and tells nobody.
type Quiet struct {
	St *Stats
}

// Handle stores the message.
func (q Quiet) Handle(ev queue.Event) {
	q.St.Last = ev.Msg
}

// Reset clears the counters.
func Reset(st *Stats) func(queue.Event) {
	return func(queue.Event) {
		st.Count = 0
		st.Total = 0
		st.Hist = nil
	}
}
