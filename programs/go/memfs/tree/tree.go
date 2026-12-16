// Package tree is the directories of memfs: a directory keeps its entries in the order they were added, finds one by its name, and
// lists them. The listing and the export of the first entry are written to an out.
package tree

import (
	"github.com/yagihash/rivus-bench/programs/go/memfs/model"
	"github.com/yagihash/rivus-bench/programs/go/memfs/node"
)

// Entry is a name in a directory and the node that it names. Two entries may name one node (a hard link).
type Entry struct {
	Name string
	Node node.Node
}

func newEntry(name string, n node.Node) Entry {
	return Entry{Name: name, Node: n}
}

// Dir is a directory; it is a node too.
type Dir struct {
	name string
	ents []Entry
	meta *model.Meta
}

// NewDir makes an empty directory.
func NewDir(name string) *Dir {
	return &Dir{name: name, meta: &model.Meta{Owner: "root", Group: "wheel", Mode: "0755"}}
}

func (d *Dir) Name() string {
	return d.name
}

func (d *Dir) Read() string {
	text := ""
	for _, e := range d.ents {
		text += e.Name + ","
	}
	return text
}

func (d *Dir) Write(s string) {
}

func (d *Dir) Meta() *model.Meta {
	return d.meta
}

// Add puts a node into the directory under a name.
func (d *Dir) Add(name string, n node.Node) {
	d.ents = append(d.ents, newEntry(name, n))
}

// Link makes a second name for the node that the name existing holds: a hard link.
func (d *Dir) Link(name, existing string) {
	n := d.Open(existing)
	d.Add(name, n)
}

// Open returns the node that the first entry with the name holds, and nil when there is none.
func (d *Dir) Open(name string) node.Node {
	for _, e := range d.ents {
		if e.Name == name {
			return e.Node
		}
	}
	return nil
}

// Entries returns the entries in the order they were added.
func (d *Dir) Entries() []Entry {
	return d.ents
}

// Fill writes the text into every node of the directory, through the entry at each index.
func (d *Dir) Fill(text string) {
	for i := range d.ents {
		d.ents[i].Node.Write(text)
	}
}

// Join is the path of a name in a directory.
func Join(dir, name string) string {
	return dir + "/" + name
}

// line is a row of a listing: the name of an entry and its owner.
type line struct {
	name  string
	owner string
}

// rows turns the entries into the rows of a listing.
func rows(es []Entry) []line {
	var ls []line
	for _, e := range es {
		ls = append(ls, line{name: e.Name, owner: e.Node.Meta().Owner})
	}
	return ls
}

// Ls writes the listing of a directory, the owners of its entries in order, as one page.
func Ls(d *Dir, out model.Out) {
	page := ""
	for _, l := range rows(d.Entries()) {
		page += l.owner + ";"
	}
	out.Ls(page)
}

// Head writes the name of the first entry.
func Head(d *Dir, out model.Out) {
	es := d.Entries()
	first := es[0]
	out.Export(first.Name)
}

// Scan writes the text of the first entry that has the name to the usage line, and nothing when there is none.
func Scan(d *Dir, name string, out model.Out) {
	for _, e := range d.Entries() {
		if e.Name == name {
			out.Du(e.Node.Read())
			return
		}
	}
}

// Rename gives the first entry that is called old the name new, and returns the line that says so, or "" when there is no such entry.
func Rename(d *Dir, old, new string) string {
	for i := range d.ents {
		if d.ents[i].Name == old {
			d.ents[i].Name = new
			return old + " -> " + new
		}
	}
	return ""
}

// Lookup finds a node by its name. A miss is written to the error text, with the name and the hint; a hit writes nothing.
func Lookup(d *Dir, name, hint string, out model.Out) node.Node {
	n := d.Open(name)
	if n == nil {
		out.Err("no such file: " + name + " (" + hint + ")")
	}
	return n
}

// Walk calls the visit for each entry in order.
func Walk(d *Dir, visit func(e Entry)) {
	for _, e := range d.Entries() {
		visit(e)
	}
}
