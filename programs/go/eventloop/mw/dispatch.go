package mw

import "github.com/yagihash/rivus-bench/programs/go/eventloop/queue"

// Route is the name of an event and the handler for it.
type Route struct {
	Name string
	H    Handler
}

// Table is the routes in order: a slice, not a map, so that the lookup has an order.
type Table []Route

// Run reads at most bound events from q and hands each to the first route with its name, or to miss.
func Run(q *queue.Queue, t Table, bound int, miss func(queue.Event)) {
loop:
	for n := 0; n < bound; n++ {
		ev, ok := q.Next()
		if !ok {
			break
		}
		for _, r := range t {
			if r.Name == ev.Name {
				r.H(ev)
				continue loop
			}
		}
		miss(ev)
	}
}
