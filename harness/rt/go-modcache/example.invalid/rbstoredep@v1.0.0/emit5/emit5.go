// Package emit5 is a client that keeps its address and name 5 fields deep and hands the address to the function it was made with.
// It is a dependency of the benchmark (docs/SPEC.md §11), written for this repository: not the program's own code.
package emit5

type netwInt struct{ addr, name int }

type transportInt struct{ net netwInt }

type confInt struct{ tr transportInt }

type optionsInt struct{ cfg confInt }

// ClientInt is a client of int values.
type ClientInt struct {
	opts optionsInt
	emit func(int)
}

// NewInt returns an empty client that emits to emit.
func NewInt(emit func(int)) *ClientInt { return &ClientInt{emit: emit} }

// Configure sets the address and the name.
func (c *ClientInt) Configure(addr, name int) {
	c.opts.cfg.tr.net.addr, c.opts.cfg.tr.net.name = addr, name
}

// Flush hands the address to emit.
func (c *ClientInt) Flush() { c.emit(c.opts.cfg.tr.net.addr) }

type netwString struct{ addr, name string }

type transportString struct{ net netwString }

type confString struct{ tr transportString }

type optionsString struct{ cfg confString }

// ClientString is a client of string values.
type ClientString struct {
	opts optionsString
	emit func(string)
}

// NewString returns an empty client that emits to emit.
func NewString(emit func(string)) *ClientString { return &ClientString{emit: emit} }

// Configure sets the address and the name.
func (c *ClientString) Configure(addr, name string) {
	c.opts.cfg.tr.net.addr, c.opts.cfg.tr.net.name = addr, name
}

// Flush hands the address to emit.
func (c *ClientString) Flush() { c.emit(c.opts.cfg.tr.net.addr) }
