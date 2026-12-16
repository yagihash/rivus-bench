// Package mount is the mount table: file systems that are found by the prefix they are mounted at. A file system holds a directory, and
// a value that is set through the table sits six levels down: the table, a mount, its file system, the directory, a node, its attributes
// and the extended attribute.
package mount

import (
	"github.com/yagihash/rivus-bench/programs/go/memfs/model"
	"github.com/yagihash/rivus-bench/programs/go/memfs/node"
	"github.com/yagihash/rivus-bench/programs/go/memfs/tree"
)

// FS is a file system: its root directory.
type FS struct {
	root *tree.Dir
}

// NewFS makes a file system with an empty root.
func NewFS() *FS {
	return &FS{root: tree.NewDir("/")}
}

// Create makes a file in the root.
func (f *FS) Create(name string, meta *model.Meta) {
	f.root.Add(name, node.NewFile(name, "", meta))
}

// Mount is a file system and the prefix it is mounted at.
type Mount struct {
	prefix string
	fs     *FS
}

// Table is the mounts in the order they were added.
type Table struct {
	mounts []Mount
}

// Mount adds a file system at a prefix.
func (t *Table) Mount(prefix string, f *FS) {
	t.mounts = append(t.mounts, Mount{prefix: prefix, fs: f})
}

// Find returns the first mount with the prefix, and nil when there is none.
func (t *Table) Find(prefix string) *Mount {
	for i := range t.mounts {
		if t.mounts[i].prefix == prefix {
			return &t.mounts[i]
		}
	}
	return nil
}

// SetX sets the extended attribute of the node called name in the file system mounted at the prefix.
func (t *Table) SetX(prefix, name, key, v string) {
	m := t.Find(prefix)
	m.fs.root.Open(name).Meta().SetX(key, v)
}

// Report writes the extended attribute of the node called name in the file system mounted at the prefix.
func (t *Table) Report(out model.Out, prefix, name, key string) {
	m := t.Find(prefix)
	out.Mounts(prefix + "=" + m.fs.root.Open(name).Meta().XAttr[key])
}
