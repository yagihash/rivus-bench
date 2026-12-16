package main

import (
	"github.com/yagihash/rivus-bench/programs/go/memfs/handle"
	"github.com/yagihash/rivus-bench/programs/go/memfs/model"
	"github.com/yagihash/rivus-bench/programs/go/memfs/node"
	"github.com/yagihash/rivus-bench/programs/go/memfs/tree"
)

// fsCreate creates a file, a second one and a link in the root, lists the root, exports its first name and the text of the file, and
// states the link and an attribute of a node that is set by the name of the attribute.
func fsCreate() {
	out := newEffects()
	r := feed(wire(request()))[0]
	root := tree.NewDir("/")
	mine := &model.Meta{Owner: r.Owner, Group: r.Group, Mode: "0644"}
	root.Add(r.Name, node.NewFile(r.Name, r.Body, mine))
	root.Add(r.Other, node.NewFile(r.Other, "x", &model.Meta{Owner: "root", Group: "wheel", Mode: "0600"}))
	root.Add("lnk", node.NewLink("lnk", r.Target))
	tree.Ls(root, out)
	tree.Head(root, out)
	file := root.Open(r.Name)
	out.Export(file.Read())
	lnk := root.Open("lnk")
	out.Stat(lnk.Read())
	m := &model.Meta{}
	m.SetGen("owner", r.Owner)
	m.SetGen("mode", r.Mode)
	out.Stat(m.GetGen("owner"))
}

// fsWrite fills the two files of the root with a text, exports the second one, fills a scratch directory twice and exports its first
// file to the scratch out, opens the first file to set its owner and group and closes it, and states an attribute that is set by name.
func fsWrite() {
	out, tmp := newEffects(), newScratch()
	r := feed(wire(request()))[0]
	root := tree.NewDir("/")
	a := node.NewFile("a.txt", "", &model.Meta{Owner: "root", Group: "wheel", Mode: "0644"})
	root.Add("a.txt", a)
	root.Add("b.txt", node.NewFile("b.txt", "", &model.Meta{Owner: "root", Group: "wheel", Mode: "0644"}))
	root.Fill(r.Body)
	es := root.Entries()
	out.Export(es[1].Node.Read())
	cp := tree.NewDir("tmp")
	cp.Add("d.txt", node.NewFile("d.txt", "", &model.Meta{Owner: "root", Group: "wheel", Mode: "0644"}))
	cp.Fill(r.Hint)
	cp.Fill("clean")
	cs := cp.Entries()
	tmp.Export(cs[0].Node.Read())
	h := handle.Open(a, handle.Options{})
	h.SetOwner(r.Owner)
	h.SetGroup(r.Group)
	h.Close(out)
	m := &model.Meta{}
	m.Set("owner", r.Owner)
	m.Set("mode", r.Mode)
	out.Stat(m.Get("owner"))
}

// fsLink makes a hard link to a file and writes through it, opens the file and writes through the handle, and reads the file back through
// its first name each time. A scratch copy of the same file is never written. The handle's trace switch is off.
func fsLink() {
	out, tmp := newEffects(), newScratch()
	r := feed(wire(request()))[0]
	root := tree.NewDir("/")
	root.Add("a", node.NewFile("a", "", &model.Meta{Owner: "root", Group: "wheel", Mode: "0644"}))
	root.Link("b", "a")
	b := root.Open("b")
	b.Write(r.Hint)
	a := root.Open("a")
	out.Export(a.Read())
	h := handle.Open(a, handle.Options{})
	h.Write(r.Body)
	out.Export(a.Read())
	h.SetGroup(r.Group)
	h.Close(out)
	out.Export(tree.Join("/", r.Name))
	out.Stat(tree.Join("/", "etc"))
	out.Stat(model.Redact(r.Mode))
	meta := a.Meta()
	meta.Mode = r.Other
	meta.Mode = "0644"
	out.Stat(meta.Mode)
	cp := tree.NewDir("copy")
	cp.Add("a", node.NewFile("a", "", &model.Meta{Owner: "root", Group: "wheel", Mode: "0644"}))
	c := cp.Open("a")
	tmp.Export(c.Read())
}
