// Package emit3 is a client that keeps its address and name 3 fields deep and hands the address to the function it was made with.
// It is a dependency of the benchmark (docs/SPEC.md §11), written for this repository: not the program's own code.
package emit3

type netwInt struct{ addr, name int }

type confInt struct{ net netwInt }

// ClientInt is a client of int values.
type ClientInt struct {
	cfg  confInt
	emit func(int)
}

// NewInt returns an empty client that emits to emit.
func NewInt(emit func(int)) *ClientInt { return &ClientInt{emit: emit} }

// Configure sets the address and the name.
func (c *ClientInt) Configure(addr, name int) {
	c.cfg.net.addr, c.cfg.net.name = addr, name
}

// Flush hands the address to emit.
func (c *ClientInt) Flush() { c.emit(c.cfg.net.addr) }

type netwString struct{ addr, name string }

type confString struct{ net netwString }

// ClientString is a client of string values.
type ClientString struct {
	cfg  confString
	emit func(string)
}

// NewString returns an empty client that emits to emit.
func NewString(emit func(string)) *ClientString { return &ClientString{emit: emit} }

// Configure sets the address and the name.
func (c *ClientString) Configure(addr, name string) {
	c.cfg.net.addr, c.cfg.net.name = addr, name
}

// Flush hands the address to emit.
func (c *ClientString) Flush() { c.emit(c.cfg.net.addr) }
