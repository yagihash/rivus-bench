// Package node is the interface of the things that a file system holds, and two of them: a file and a link. The third, the directory, is in
// package tree, which holds the entries.
package node

import "github.com/yagihash/rivus-bench/programs/go/memfs/model"

// Node is a thing in the file system: it has a name, a text that is read and written, and attributes.
type Node interface {
	Name() string
	Read() string
	Write(s string)
	Meta() *model.Meta
}

// File is a file: its text is its body.
type File struct {
	name string
	body string
	meta *model.Meta
}

// NewFile makes a file with its attributes.
func NewFile(name, body string, meta *model.Meta) *File {
	return &File{name: name, body: body, meta: meta}
}

func (f *File) Name() string {
	return f.name
}

func (f *File) Read() string {
	return f.body
}

func (f *File) Write(s string) {
	f.body = s
}

func (f *File) Meta() *model.Meta {
	return f.meta
}

// Link is a symbolic link: reading it gives its target, and writing it changes nothing.
type Link struct {
	name   string
	target string
	meta   *model.Meta
}

// NewLink makes a link to the target.
func NewLink(name, target string) *Link {
	return &Link{name: name, target: target, meta: &model.Meta{Owner: "root", Group: "wheel", Mode: "0777"}}
}

func (l *Link) Name() string {
	return l.name
}

func (l *Link) Read() string {
	return l.target
}

func (l *Link) Write(s string) {
}

func (l *Link) Meta() *model.Meta {
	return l.meta
}
