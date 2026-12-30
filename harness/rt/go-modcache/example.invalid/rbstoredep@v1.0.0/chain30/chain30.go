// Package chain30 is a client that hands its address on through 30 fields.
// It is a dependency of the benchmark (docs/SPEC.md §11), written for this repository: not the program's own code.
package chain30

// ClientInt is a client of int values.
type ClientInt struct {
	f01  int
	f02  int
	f03  int
	f04  int
	f05  int
	f06  int
	f07  int
	f08  int
	f09  int
	f10  int
	f11  int
	f12  int
	f13  int
	f14  int
	f15  int
	f16  int
	f17  int
	f18  int
	f19  int
	f20  int
	f21  int
	f22  int
	f23  int
	f24  int
	f25  int
	f26  int
	f27  int
	f28  int
	f29  int
	f30  int
	name int
}

// NewInt returns an empty client.
func NewInt() *ClientInt { return &ClientInt{} }

// Configure sets the address and the name.
func (c *ClientInt) Configure(addr, name int) {
	c.f01, c.name = addr, name
}

// Prepare hands the address on.
func (c *ClientInt) Prepare() {
	c.f02 = c.f01
	c.f03 = c.f02
	c.f04 = c.f03
	c.f05 = c.f04
	c.f06 = c.f05
	c.f07 = c.f06
	c.f08 = c.f07
	c.f09 = c.f08
	c.f10 = c.f09
	c.f11 = c.f10
	c.f12 = c.f11
	c.f13 = c.f12
	c.f14 = c.f13
	c.f15 = c.f14
	c.f16 = c.f15
	c.f17 = c.f16
	c.f18 = c.f17
	c.f19 = c.f18
	c.f20 = c.f19
	c.f21 = c.f20
	c.f22 = c.f21
	c.f23 = c.f22
	c.f24 = c.f23
	c.f25 = c.f24
	c.f26 = c.f25
	c.f27 = c.f26
	c.f28 = c.f27
	c.f29 = c.f28
	c.f30 = c.f29
}

// Addr returns the address.
func (c *ClientInt) Addr() int { return c.f30 }

// Name returns the name.
func (c *ClientInt) Name() int { return c.name }

// ClientString is a client of string values.
type ClientString struct {
	f01  string
	f02  string
	f03  string
	f04  string
	f05  string
	f06  string
	f07  string
	f08  string
	f09  string
	f10  string
	f11  string
	f12  string
	f13  string
	f14  string
	f15  string
	f16  string
	f17  string
	f18  string
	f19  string
	f20  string
	f21  string
	f22  string
	f23  string
	f24  string
	f25  string
	f26  string
	f27  string
	f28  string
	f29  string
	f30  string
	name string
}

// NewString returns an empty client.
func NewString() *ClientString { return &ClientString{} }

// Configure sets the address and the name.
func (c *ClientString) Configure(addr, name string) {
	c.f01, c.name = addr, name
}

// Prepare hands the address on.
func (c *ClientString) Prepare() {
	c.f02 = c.f01
	c.f03 = c.f02
	c.f04 = c.f03
	c.f05 = c.f04
	c.f06 = c.f05
	c.f07 = c.f06
	c.f08 = c.f07
	c.f09 = c.f08
	c.f10 = c.f09
	c.f11 = c.f10
	c.f12 = c.f11
	c.f13 = c.f12
	c.f14 = c.f13
	c.f15 = c.f14
	c.f16 = c.f15
	c.f17 = c.f16
	c.f18 = c.f17
	c.f19 = c.f18
	c.f20 = c.f19
	c.f21 = c.f20
	c.f22 = c.f21
	c.f23 = c.f22
	c.f24 = c.f23
	c.f25 = c.f24
	c.f26 = c.f25
	c.f27 = c.f26
	c.f28 = c.f27
	c.f29 = c.f28
	c.f30 = c.f29
}

// Addr returns the address.
func (c *ClientString) Addr() string { return c.f30 }

// Name returns the name.
func (c *ClientString) Name() string { return c.name }
