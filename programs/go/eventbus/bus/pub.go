package bus

// Publish is the one producer: it says it is up, sends the events one by one on ch, and closes ch after the last.
func Publish(ch chan<- Event, up chan<- struct{}, evs []Event) {
	close(up)
	for _, ev := range evs {
		ch <- ev
	}
	close(ch)
}

// Drain takes the events from ch in order until the producer closes it, and gives each to the bus; an event that no subscriber
// took goes to dead.
func Drain(b *Bus, ch <-chan Event, dead func(Event)) {
	for ev := range ch {
		n := b.Dispatch(ev)
		if n == 0 {
			dead(ev)
		}
	}
}
