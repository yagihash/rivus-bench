// Package wrapopt holds functional options of one form: a func(*Config) wrapped in a struct, behind an interface.
// It is a dependency of the options axis of the benchmark (docs/SPEC.md §11), written for this repository: not the program's own code.
package wrapopt

// Config is what New builds from its options.
type Config struct {
	str, otherStr string
	num, otherNum int
}

// Option changes a Config.
type Option interface {
	apply(*Config)
}

type funcOption struct {
	f func(*Config)
}

func (o *funcOption) apply(c *Config) { o.f(c) }

func newFuncOption(f func(*Config)) *funcOption {
	return &funcOption{f: f}
}

// New applies the options in order.
func New(opts ...Option) *Config {
	c := &Config{}
	for _, o := range opts {
		o.apply(c)
	}
	return c
}

// WithString sets the value that GetString returns.
func WithString(v string) Option {
	return newFuncOption(func(c *Config) {
		c.str = v
	})
}

// WithInt sets the value that GetInt returns.
func WithInt(v int) Option {
	return newFuncOption(func(c *Config) {
		c.num = v
	})
}

// WithOtherString sets a second string, apart from the one of WithString.
func WithOtherString(v string) Option {
	return newFuncOption(func(c *Config) {
		c.otherStr = v
	})
}

// WithOtherInt sets a second int, apart from the one of WithInt.
func WithOtherInt(v int) Option {
	return newFuncOption(func(c *Config) {
		c.otherNum = v
	})
}

// GetString returns the value of WithString.
func (c *Config) GetString() string { return c.str }

// GetInt returns the value of WithInt.
func (c *Config) GetInt() int { return c.num }
