// Package model holds the types that every layer of memfs shares: the attributes of a node, the request that a client sends, and the out
// that the layers write to.
package model

//go:generate go run ../gen

// Meta is the attributes of a node.
type Meta struct {
	Owner string
	Group string
	Mode  string
}

// Get returns the attribute that is called name, and "-" for a name that is not one. The name is a string constant at the call sites.
func (m *Meta) Get(name string) string {
	switch name {
	case "owner":
		return m.Owner
	case "group":
		return m.Group
	case "mode":
		return m.Mode
	}
	return "-"
}

// Set sets the attribute that is called name; a name that is not one is ignored.
func (m *Meta) Set(name, v string) {
	switch name {
	case "owner":
		m.Owner = v
	case "group":
		m.Group = v
	case "mode":
		m.Mode = v
	}
}

// Redact hides a value: whatever it is given, it answers the same text.
func Redact(s string) string {
	return "***"
}

// Req is what a client sends: the name of a new file and the name of a second one, the text of the first, its owner, group and mode, the
// target of a link, and a hint that a scenario writes somewhere of its own.
type Req struct {
	Name   string
	Other  string
	Body   string
	Owner  string
	Group  string
	Mode   string
	Target string
	Hint   string
}

// Out is where the layers write to: the listing, the export, the stat line and the close line.
type Out interface {
	Ls(page string)
	Export(line string)
	Stat(line string)
	Close(line string)
}
