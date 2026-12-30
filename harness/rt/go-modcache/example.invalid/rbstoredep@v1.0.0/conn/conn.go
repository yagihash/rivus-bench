// Package conn is a client that keeps its config and copies the address to dial from it.
// It is a dependency of the benchmark (docs/SPEC.md §11), written for this repository: not the program's own code.
package conn

// NetInt is the address and the name of an int connection.
type NetInt struct{ Addr, Name int }

// ConfigInt is what OpenInt takes.
type ConfigInt struct{ Net NetInt }

type dialInt struct{ addr int }

type connInt struct{ dial dialInt }

// ClientInt is a client of int values.
type ClientInt struct {
	cfg  ConfigInt
	conn connInt
}

// OpenInt returns a client of the config.
func OpenInt(cfg ConfigInt) *ClientInt { return &ClientInt{cfg: cfg} }

// Prepare makes the address to dial from the config.
func (c *ClientInt) Prepare() { c.conn.dial.addr = c.cfg.Net.Addr }

// Addr returns the address.
func (c *ClientInt) Addr() int { return c.conn.dial.addr }

// NetString is the address and the name of a string connection.
type NetString struct{ Addr, Name string }

// ConfigString is what OpenString takes.
type ConfigString struct{ Net NetString }

type dialString struct{ addr string }

type connString struct{ dial dialString }

// ClientString is a client of string values.
type ClientString struct {
	cfg  ConfigString
	conn connString
}

// OpenString returns a client of the config.
func OpenString(cfg ConfigString) *ClientString { return &ClientString{cfg: cfg} }

// Prepare makes the address to dial from the config.
func (c *ClientString) Prepare() { c.conn.dial.addr = c.cfg.Net.Addr }

// Addr returns the address.
func (c *ClientString) Addr() string { return c.conn.dial.addr }
