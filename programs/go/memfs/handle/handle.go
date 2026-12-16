// Package handle is an open file: a handle holds an open file, which holds the inode that it reads and writes through. The owner of the
// node is four field hops from the handle.
package handle

import (
	"github.com/yagihash/rivus-bench/programs/go/memfs/model"
	"github.com/yagihash/rivus-bench/programs/go/memfs/node"
)

// Options are the switches of a handle: Trace makes Close write the group too.
type Options struct {
	Trace bool
}

// Inode is what an open file stands for: the node and its attributes, which are the node's own.
type Inode struct {
	meta *model.Meta
	node node.Node
}

// OpenFile is the open file of a handle.
type OpenFile struct {
	inode *Inode
}

// Handle is what Open gives back.
type Handle struct {
	file *OpenFile
	opts Options
}

// Table is the descriptors of a process: two slots, each of which holds a handle or nil.
type Table struct {
	Slots [2]*Handle
}

// First returns the owner of the node that the first slot holds: the table, the slot, the open file, the inode, the attributes and the
// owner, five fields down.
func (t *Table) First() string {
	return t.Slots[0].file.inode.meta.Owner
}

// Open opens a node.
func Open(n node.Node, opts Options) *Handle {
	return &Handle{file: &OpenFile{inode: &Inode{meta: n.Meta(), node: n}}, opts: opts}
}

// Owner returns the owner of the node.
func (h *Handle) Owner() string {
	return h.file.inode.meta.Owner
}

// SetOwner sets the owner of the node.
func (h *Handle) SetOwner(o string) {
	h.file.inode.meta.Owner = o
}

// SetGroup sets the group of the node.
func (h *Handle) SetGroup(g string) {
	h.file.inode.meta.Group = g
}

// Write writes into the node that the handle holds.
func (h *Handle) Write(s string) {
	h.file.inode.node.Write(s)
}

// Close writes the owner of the node, and with Trace its group.
func (h *Handle) Close(out model.Out) {
	out.Close(h.file.inode.meta.Owner)
	if h.opts.Trace {
		out.Stat(h.file.inode.meta.Group)
	}
}
