// Package snap is the snapshot of a file: a copy of its text and a shallow copy of its attributes, which keeps the map of the extended
// attributes that the file has. A write to the file after the snapshot does not change the text of the snapshot.
package snap

import (
	"github.com/yagihash/rivus-bench/programs/go/memfs/model"
	"github.com/yagihash/rivus-bench/programs/go/memfs/node"
)

// Inode is the attributes that the snapshot holds.
type Inode struct {
	meta model.Meta
}

// File is the file of the snapshot.
type File struct {
	inode *Inode
}

// Snap is a snapshot: the text at the time and the file.
type Snap struct {
	body string
	file *File
}

// Take makes a snapshot of a node.
func Take(n node.Node) *Snap {
	return &Snap{body: n.Read(), file: &File{inode: &Inode{meta: *n.Meta()}}}
}

// Set replaces the attributes of the snapshot by a shallow write of a value.
func (s *Snap) Set(meta model.Meta) {
	s.file.inode.meta = meta
}

// Report writes the text of the snapshot and the extended attribute that is called key.
func (s *Snap) Report(out model.Out, key string) {
	out.Snap(s.body)
	out.Snap(s.file.inode.meta.XAttr[key])
}
