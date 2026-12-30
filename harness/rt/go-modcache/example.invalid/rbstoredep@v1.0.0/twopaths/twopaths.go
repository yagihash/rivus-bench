// Package twopaths is a client that sets its address both directly and through six steps.
// It is a dependency of the benchmark (docs/SPEC.md §11), written for this repository: not the program's own code.
package twopaths

type netwInt struct{ addr, name int }

type confInt struct{ net netwInt }

// ClientInt is a client of int values.
type ClientInt struct {
	cfg confInt
	s1  int
	s2  int
	s3  int
	s4  int
	s5  int
	s6  int
}

// NewInt returns an empty client.
func NewInt() *ClientInt { return &ClientInt{} }

// Configure sets the address and the name.
func (c *ClientInt) Configure(addr, name int) {
	c.cfg.net.addr, c.cfg.net.name = addr, name
	c.step1(addr)
}

func (c *ClientInt) step1(v int) {
	c.s1 = v
	c.step2(c.s1)
}

func (c *ClientInt) step2(v int) {
	c.s2 = v
	c.step3(c.s2)
}

func (c *ClientInt) step3(v int) {
	c.s3 = v
	c.step4(c.s3)
}

func (c *ClientInt) step4(v int) {
	c.s4 = v
	c.step5(c.s4)
}

func (c *ClientInt) step5(v int) {
	c.s5 = v
	c.step6(c.s5)
}

func (c *ClientInt) step6(v int) {
	c.s6 = v
	c.cfg.net.addr = c.s6
}

// Addr returns the address.
func (c *ClientInt) Addr() int { return c.cfg.net.addr }

type netwString struct{ addr, name string }

type confString struct{ net netwString }

// ClientString is a client of string values.
type ClientString struct {
	cfg confString
	s1  string
	s2  string
	s3  string
	s4  string
	s5  string
	s6  string
}

// NewString returns an empty client.
func NewString() *ClientString { return &ClientString{} }

// Configure sets the address and the name.
func (c *ClientString) Configure(addr, name string) {
	c.cfg.net.addr, c.cfg.net.name = addr, name
	c.step1(addr)
}

func (c *ClientString) step1(v string) {
	c.s1 = v
	c.step2(c.s1)
}

func (c *ClientString) step2(v string) {
	c.s2 = v
	c.step3(c.s2)
}

func (c *ClientString) step3(v string) {
	c.s3 = v
	c.step4(c.s3)
}

func (c *ClientString) step4(v string) {
	c.s4 = v
	c.step5(c.s4)
}

func (c *ClientString) step5(v string) {
	c.s5 = v
	c.step6(c.s5)
}

func (c *ClientString) step6(v string) {
	c.s6 = v
	c.cfg.net.addr = c.s6
}

// Addr returns the address.
func (c *ClientString) Addr() string { return c.cfg.net.addr }
