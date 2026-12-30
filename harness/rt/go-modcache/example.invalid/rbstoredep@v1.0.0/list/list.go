// Package list is a client that keeps each address and name it is configured with in a list.
// It is a dependency of the benchmark (docs/SPEC.md §11), written for this repository: not the program's own code.
package list

type netwInt struct{ addr, name int }

type peerInt struct{ net netwInt }

// ClientInt is a client of int values.
type ClientInt struct {
	peers []peerInt
}

// NewInt returns an empty client.
func NewInt() *ClientInt { return &ClientInt{} }

// Configure sets the address and the name.
func (c *ClientInt) Configure(addr, name int) {
	c.peers = append(c.peers, peerInt{net: netwInt{addr: addr, name: name}})
}

// Addr returns the address.
func (c *ClientInt) Addr() int { return c.peers[0].net.addr }

type netwString struct{ addr, name string }

type peerString struct{ net netwString }

// ClientString is a client of string values.
type ClientString struct {
	peers []peerString
}

// NewString returns an empty client.
func NewString() *ClientString { return &ClientString{} }

// Configure sets the address and the name.
func (c *ClientString) Configure(addr, name string) {
	c.peers = append(c.peers, peerString{net: netwString{addr: addr, name: name}})
}

// Addr returns the address.
func (c *ClientString) Addr() string { return c.peers[0].net.addr }
