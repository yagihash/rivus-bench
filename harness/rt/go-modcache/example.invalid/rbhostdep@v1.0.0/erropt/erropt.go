// Package erropt holds functional options of one form: a func(*Config) error.
// It is a dependency of the options axis of the benchmark (docs/SPEC.md §11), written for this repository: not the program's own code.
package erropt

// Config is what New builds from its options.
type Config struct {
	str, otherStr string
	num, otherNum int
}

// Option changes a Config, or says why it cannot.
type Option func(*Config) error

// New applies the options in order and stops at the first error.
func New(opts ...Option) (*Config, error) {
	c := &Config{}
	for _, o := range opts {
		if err := o(c); err != nil {
			return nil, err
		}
	}
	return c, nil
}

// WithString sets the value that GetString returns.
func WithString(v string) Option {
	return func(c *Config) error {
		c.str = v
		return nil
	}
}

// WithInt sets the value that GetInt returns.
func WithInt(v int) Option {
	return func(c *Config) error {
		c.num = v
		return nil
	}
}

// WithOtherString sets a second string, apart from the one of WithString.
func WithOtherString(v string) Option {
	return func(c *Config) error {
		c.otherStr = v
		return nil
	}
}

// WithOtherInt sets a second int, apart from the one of WithInt.
func WithOtherInt(v int) Option {
	return func(c *Config) error {
		c.otherNum = v
		return nil
	}
}

// GetString returns the value of WithString.
func (c *Config) GetString() string { return c.str }

// GetInt returns the value of WithInt.
func (c *Config) GetInt() int { return c.num }
