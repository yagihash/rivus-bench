// Package funcopt holds functional options of one form: a func(*Config).
// It is a dependency of the options axis of the benchmark (docs/SPEC.md §11), written for this repository: not the program's own code.
package funcopt

// Config is what New builds from its options.
type Config struct {
	str, otherStr string
	num, otherNum int
}

// Option changes a Config.
type Option func(*Config)

// New applies the options in order.
func New(opts ...Option) *Config {
	c := &Config{}
	for _, o := range opts {
		o(c)
	}
	return c
}

// WithString sets the value that GetString returns.
func WithString(v string) Option {
	return func(c *Config) {
		c.str = v
	}
}

// WithInt sets the value that GetInt returns.
func WithInt(v int) Option {
	return func(c *Config) {
		c.num = v
	}
}

// WithOtherString sets a second string, apart from the one of WithString.
func WithOtherString(v string) Option {
	return func(c *Config) {
		c.otherStr = v
	}
}

// WithOtherInt sets a second int, apart from the one of WithInt.
func WithOtherInt(v int) Option {
	return func(c *Config) {
		c.otherNum = v
	}
}

// IntoString writes to p what GetString would return at the point where the option is applied.
func IntoString(p *string) Option {
	return func(c *Config) {
		*p = c.str
	}
}

// IntoInt writes to p what GetInt would return at the point where the option is applied.
func IntoInt(p *int) Option {
	return func(c *Config) {
		*p = c.num
	}
}

// GetString returns the value of WithString.
func (c *Config) GetString() string { return c.str }

// GetInt returns the value of WithInt.
func (c *Config) GetInt() int { return c.num }
