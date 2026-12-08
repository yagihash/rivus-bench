package queue

import (
	"strconv"

	"github.com/yagihash/rivus-bench/programs/go/eventloop/fakes"
)

// Event is one entry of the queue: the handler it is for, a number and a message.
type Event struct {
	Name string
	N    int
	Msg  string
}

// String is the text of an event in the log; fmt calls it.
func (e Event) String() string {
	return "ev " + e.Name + " " + strconv.Itoa(e.N)
}

// names maps the kind of a frame to the name of a handler.
var names = []string{"", "add", "note", "reset", "ping"}

// Queue reads events from the fake connection, in order.
type Queue struct {
	conn *fakes.Conn
}

// New makes a queue over c.
func New(c *fakes.Conn) *Queue {
	return &Queue{conn: c}
}

// Next returns the next event, and false at the end of the queue or at a frame of an unknown kind.
func (q *Queue) Next() (Event, bool) {
	f := q.conn.Read()
	if f.Kind < 1 || f.Kind >= len(names) {
		return Event{}, false
	}
	return Event{Name: names[f.Kind], N: f.N, Msg: f.Text}, true
}
