package bus

// Event is one message of the bus: the topic it is for, a number and a text.
type Event struct {
	Topic string
	N     int
	Text  string
}

// Subscriber takes the events of the topics it subscribed to.
type Subscriber interface {
	Handle(ev Event)
}

// Func makes a subscriber of a closure.
type Func func(ev Event)

// Handle calls the closure.
func (f Func) Handle(ev Event) {
	f(ev)
}

type entry struct {
	topic string
	sub   Subscriber
}

// Bus holds its subscribers in a slice, in the order they subscribed: an event goes to them in that order.
type Bus struct {
	subs []entry
}

// Subscribe adds s to the subscribers of a topic.
func (b *Bus) Subscribe(topic string, s Subscriber) {
	b.subs = append(b.subs, entry{topic, s})
}

// Dispatch gives the event to each subscriber of its topic and returns how many there were.
func (b *Bus) Dispatch(ev Event) int {
	n := 0
	for _, e := range b.subs {
		if e.topic == ev.Topic {
			e.sub.Handle(ev)
			n++
		}
	}
	return n
}
