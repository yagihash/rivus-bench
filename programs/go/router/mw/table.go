package mw

// Box is what a table handler writes.
type Box struct{ Out string }

// Named is an element of a handler table: a name and a function value.
type Named struct {
	Name string
	Run  func(b *Box)
}

// Pick wraps the table's handlers in a middleware closure and returns the one called name; no such name gives a handler that does nothing.
func Pick(tab []Named, name string) func(b *Box) {
	wrap := func(next func(b *Box)) func(b *Box) {
		return func(b *Box) {
			next(b)
		}
	}
	for _, e := range tab {
		if e.Name == name {
			return wrap(e.Run)
		}
	}
	return func(b *Box) {
		b.Out = ""
	}
}
