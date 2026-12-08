// Package fakes holds the in-process stand-ins for the network, the file system and the database (docs/G15-PLAN.md §2). They are ordered
// slices with linear search: no map, no goroutine, no clock, no real I/O, and no call of a source or a sink.
package fakes

// Frame is one unit of the wire: a kind, a number and a text.
type Frame struct {
	Kind int
	N    int
	Text string
}

// Conn is a fake connection: an ordered inbox that the scenario was given, and an outbox.
type Conn struct {
	in  []Frame
	out []Frame
	pos int
}

// Push puts a frame at the end of the inbox.
func (c *Conn) Push(f Frame) {
	c.in = append(c.in, f)
}

// Read returns the next frame of the inbox, and a frame of kind -1 when there is none.
func (c *Conn) Read() Frame {
	if c.pos >= len(c.in) {
		return Frame{Kind: -1}
	}
	f := c.in[c.pos]
	c.pos++
	return f
}

// Write appends a frame to the outbox.
func (c *Conn) Write(f Frame) {
	c.out = append(c.out, f)
}

// Sent returns the outbox in the order of the writes.
func (c *Conn) Sent() []Frame {
	return c.out
}
