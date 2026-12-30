// Package new3 is a client that keeps its address and name 3 fields deep, built by New.
// It is a dependency of the benchmark (docs/SPEC.md §11), written for this repository: not the program's own code.
package new3

type netwInt struct{ addr, name int }

type confInt struct{ net netwInt }

// ClientInt is a client of int values.
type ClientInt struct{ cfg confInt }

// NewInt returns a client of the address and the name.
func NewInt(addr, name int) *ClientInt {
	return &ClientInt{cfg: confInt{net: netwInt{addr: addr, name: name}}}
}

// Addr returns the address.
func (c *ClientInt) Addr() int { return c.cfg.net.addr }

type netwString struct{ addr, name string }

type confString struct{ net netwString }

// ClientString is a client of string values.
type ClientString struct{ cfg confString }

// NewString returns a client of the address and the name.
func NewString(addr, name string) *ClientString {
	return &ClientString{cfg: confString{net: netwString{addr: addr, name: name}}}
}

// Addr returns the address.
func (c *ClientString) Addr() string { return c.cfg.net.addr }
