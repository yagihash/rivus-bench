// Package new4 is a client that keeps its address and name 4 fields deep, built by New.
// It is a dependency of the benchmark (docs/SPEC.md §11), written for this repository: not the program's own code.
package new4

type netwInt struct{ addr, name int }

type transportInt struct{ net netwInt }

type confInt struct{ tr transportInt }

// ClientInt is a client of int values.
type ClientInt struct{ cfg confInt }

// NewInt returns a client of the address and the name.
func NewInt(addr, name int) *ClientInt {
	return &ClientInt{cfg: confInt{tr: transportInt{net: netwInt{addr: addr, name: name}}}}
}

// Addr returns the address.
func (c *ClientInt) Addr() int { return c.cfg.tr.net.addr }

type netwString struct{ addr, name string }

type transportString struct{ net netwString }

type confString struct{ tr transportString }

// ClientString is a client of string values.
type ClientString struct{ cfg confString }

// NewString returns a client of the address and the name.
func NewString(addr, name string) *ClientString {
	return &ClientString{cfg: confString{tr: transportString{net: netwString{addr: addr, name: name}}}}
}

// Addr returns the address.
func (c *ClientString) Addr() string { return c.cfg.tr.net.addr }
