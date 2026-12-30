// Package new5 is a client that keeps its address and name 5 fields deep, built by New.
// It is a dependency of the benchmark (docs/SPEC.md §11), written for this repository: not the program's own code.
package new5

type netwInt struct{ addr, name int }

type transportInt struct{ net netwInt }

type confInt struct{ tr transportInt }

type optionsInt struct{ cfg confInt }

// ClientInt is a client of int values.
type ClientInt struct{ opts optionsInt }

// NewInt returns a client of the address and the name.
func NewInt(addr, name int) *ClientInt {
	return &ClientInt{opts: optionsInt{cfg: confInt{tr: transportInt{net: netwInt{addr: addr, name: name}}}}}
}

// Addr returns the address.
func (c *ClientInt) Addr() int { return c.opts.cfg.tr.net.addr }

type netwString struct{ addr, name string }

type transportString struct{ net netwString }

type confString struct{ tr transportString }

type optionsString struct{ cfg confString }

// ClientString is a client of string values.
type ClientString struct{ opts optionsString }

// NewString returns a client of the address and the name.
func NewString(addr, name string) *ClientString {
	return &ClientString{opts: optionsString{cfg: confString{tr: transportString{net: netwString{addr: addr, name: name}}}}}
}

// Addr returns the address.
func (c *ClientString) Addr() string { return c.opts.cfg.tr.net.addr }
