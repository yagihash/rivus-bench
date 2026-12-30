// Package set5 is a client that keeps its address and name 5 fields deep, set by Configure.
// It is a dependency of the benchmark (docs/SPEC.md §11), written for this repository: not the program's own code.
package set5

type netwInt struct{ addr, name int }

type transportInt struct{ net netwInt }

type confInt struct{ tr transportInt }

type optionsInt struct{ cfg confInt }

// ClientInt is a client of int values.
type ClientInt struct{ opts optionsInt }

// NewInt returns an empty client.
func NewInt() *ClientInt { return &ClientInt{} }

// Configure sets the address and the name.
func (c *ClientInt) Configure(addr, name int) {
	c.opts.cfg.tr.net.addr, c.opts.cfg.tr.net.name = addr, name
}

// Addr returns the address.
func (c *ClientInt) Addr() int { return c.opts.cfg.tr.net.addr }

type netwString struct{ addr, name string }

type transportString struct{ net netwString }

type confString struct{ tr transportString }

type optionsString struct{ cfg confString }

// ClientString is a client of string values.
type ClientString struct{ opts optionsString }

// NewString returns an empty client.
func NewString() *ClientString { return &ClientString{} }

// Configure sets the address and the name.
func (c *ClientString) Configure(addr, name string) {
	c.opts.cfg.tr.net.addr, c.opts.cfg.tr.net.name = addr, name
}

// Addr returns the address.
func (c *ClientString) Addr() string { return c.opts.cfg.tr.net.addr }
