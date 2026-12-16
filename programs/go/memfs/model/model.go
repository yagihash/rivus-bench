// Package model holds the types that every layer of memfs shares: the attributes of a node, the request that a client sends, and the out
// that the layers write to.
package model

import "sort"

//go:generate go run ../gen

// Meta is the attributes of a node.
type Meta struct {
	Owner string
	Group string
	Mode  string
	XAttr map[string]string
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

// SetX sets the extended attribute that is called key.
func (m *Meta) SetX(key, v string) {
	if m.XAttr == nil {
		m.XAttr = map[string]string{}
	}
	m.XAttr[key] = v
}

// Keys returns the names of the extended attributes in sorted order.
func (m *Meta) Keys() []string {
	var ks []string
	for k := range m.XAttr {
		ks = append(ks, k)
	}
	sort.Strings(ks)
	return ks
}

// FillX writes a value over the value of every extended attribute, in the order of the keys.
func (m *Meta) FillX(v string) {
	for _, k := range m.Keys() {
		m.XAttr[k] = v
	}
}

// XPage is the values of the extended attributes in the order of the keys, as one page; the keys are not in it.
func (m *Meta) XPage() string {
	page := ""
	for _, k := range m.Keys() {
		page += m.XAttr[k] + ";"
	}
	return page
}

// Redact hides a value: whatever it is given, it answers the same text.
func Redact(s string) string {
	return "***"
}

// Req is what a client sends: the name of a new file and the name of a second one, the text of the first, its owner, group and mode, the
// target of a link, a hint that a scenario writes somewhere of its own, the key and the value of an extended attribute, the user and the
// working directory of a session, the names of two attributes that a client asks about, the new name of a rename, the flags and the
// offset of an open, a mount point, the label of an audit, the limit of a quota and the label of a manifest.
type Req struct {
	Name    string
	Other   string
	Body    string
	Owner   string
	Group   string
	Mode    string
	Target  string
	Hint    string
	XKey    string
	XVal    string
	User    string
	Cwd     string
	Attr    string
	Attr2   string
	NewName string
	Flags   int
	Off     int
	MPoint  string
	Label   string
	Quota   string
	SLabel  string
}

// Out is where the layers write to: the listing, the export, the stat line, the close line, the usage line of a scan, the snapshot
// report, the line of a mount and the replayed journal, the error text, the feed's echo, and the audit, quota and manifest lines of a walk.
type Out interface {
	Ls(page string)
	Export(line string)
	Stat(line string)
	Close(line string)
	Du(line string)
	Snap(line string)
	Mounts(line string)
	Journal(line string)
	Err(text string)
	Feed(line string)
	Audit(line string)
	Quota(line string)
	Manifest(line string)
}
