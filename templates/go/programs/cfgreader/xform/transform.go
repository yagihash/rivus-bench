package xform

import (
	"strconv"

	"github.com/yagihash/rivus-bench/programs/go/cfgreader/conf"
)

// Config is what the program reads from its files.
type Config struct {
	Host string
	Port int
	TTL  int
	Name string
	Mode string
}

// aliases are the old names of keys, and the names they have now.
var aliases = []conf.Entry{{Key: "hostname", Val: "host"}, {Key: "title", Val: "name"}}

// Rename gives a key its current name.
func Rename(key string) string {
	for _, a := range aliases {
		if a.Key == key {
			return a.Val
		}
	}
	return key
}

// Apply sets the fields of cfg that the entries name.
func Apply(cfg *Config, es []conf.Entry) {
	for _, e := range es {
		switch Rename(e.Key) {
		case "host":
			cfg.Host = e.Val
		case "name":
			cfg.Name = e.Val
		case "port":
			cfg.Port = number(e.Val)
		case "ttl":
			cfg.TTL = number(e.Val)
			if cfg.TTL < 0 {
				cfg.TTL = 0
			}
		case "mode":
			cfg.Mode = mode(e.Val)
		}
	}
}

// Merge lets the fields that over sets take the place of those of dst.
func Merge(dst *Config, over Config) {
	if over.Host != "" {
		dst.Host = over.Host
	}
	if over.Name != "" {
		dst.Name = over.Name
	}
	if over.Port != 0 {
		dst.Port = over.Port
	}
	if over.TTL != 0 {
		dst.TTL = over.TTL
	}
	if over.Mode != "" {
		dst.Mode = over.Mode
	}
}

func number(s string) int {
	n, _ := strconv.Atoi(s)
	return n
}

// mode is the mode that a word names; a word that the program does not know is the standard mode.
func mode(w string) string {
	switch w {
	case "fast", "turbo":
		return "fast"
	case "slow":
		return "slow"
	}
	return "std"
}
