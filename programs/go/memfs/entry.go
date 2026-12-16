package main

import (
	"github.com/yagihash/rivus-bench/programs/go/memfs/handle"
	"github.com/yagihash/rivus-bench/programs/go/memfs/journal"
	"github.com/yagihash/rivus-bench/programs/go/memfs/model"
	"github.com/yagihash/rivus-bench/programs/go/memfs/mount"
	"github.com/yagihash/rivus-bench/programs/go/memfs/node"
	"github.com/yagihash/rivus-bench/programs/go/memfs/snap"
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
// file to the scratch out, opens the first file to set its owner and group and closes it, states an attribute that is set by name, exports
// a group that is set by a generated dispatch, and replays a journal in a database and one in memory.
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
	g := &model.Meta{}
	g.SetGen("group", r.Group)
	g.SetGen("grp2", r.XKey)
	out.Export(g.GetGen("group"))
	jr := journal.NewDB()
	jr.Append(journal.Record{Op: "create", Name: r.Name})
	jr.Replay(out)
	mj := journal.NewMem()
	mj.Append(journal.Record{Op: "tmp", Name: "scratch"})
	mj.Replay(tmp)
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

// fsStat writes a value over the extended attributes of a node and states them, and sets the owner of two handles in the slots of a
// table, and closes the first.
func fsStat() {
	out := newEffects()
	r := feed(wire(request()))[0]
	m := &model.Meta{}
	m.SetX(r.XKey, "a")
	m.SetX("zz", "b")
	m.FillX(r.XVal)
	out.Stat(m.XPage())
	tbl := &handle.Table{}
	tbl.Slots[0] = handle.Open(node.NewFile("a", "", &model.Meta{Owner: "root", Group: "wheel", Mode: "0644"}), handle.Options{})
	tbl.Slots[1] = handle.Open(node.NewFile("b", "", &model.Meta{Owner: "root", Group: "wheel", Mode: "0644"}), handle.Options{})
	tbl.Slots[0].SetOwner(r.User)
	tbl.Slots[1].SetOwner(r.Cwd)
	tbl.Slots[0].Close(out)
}

// fsWalk scans a directory of two files for the first, exports nothing else, and reads the first of two records of a journal.
func fsWalk() {
	out := newEffects()
	r := feed(wire(request()))[0]
	d := tree.NewDir("/")
	d.Add("a.txt", node.NewFile("a.txt", r.Body, &model.Meta{Owner: "root", Group: "wheel", Mode: "0644"}))
	d.Add("b.txt", node.NewFile("b.txt", r.Hint, &model.Meta{Owner: "root", Group: "wheel", Mode: "0644"}))
	tree.Scan(d, "a.txt", out)
	jr := journal.NewDB()
	jr.Append(journal.Record{Op: "create", Name: r.Name})
	jr.Append(journal.Record{Op: "create", Name: r.Other})
	rec := jr.Next()
	out.Journal(rec.Op + " " + rec.Name)
}

// fsSnap snapshots a file whose text is a hint, writes the file afterwards, replaces the attributes of the snapshot by a value that holds
// an extended attribute and the group, and reports the snapshot.
func fsSnap() {
	out := newEffects()
	r := feed(wire(request()))[0]
	f := node.NewFile("a.txt", "", &model.Meta{Owner: "root", Group: "wheel", Mode: "0644", XAttr: map[string]string{"k": "init"}})
	f.Write(r.Hint)
	sn := snap.Take(f)
	f.Write(r.Body)
	m := model.Meta{Group: r.Group}
	m.SetX("k", r.XVal)
	sn.Set(m)
	sn.Report(out, "k")
}

// fsMount mounts two file systems, sets the same extended attribute of a file in each, and reports the one at the root.
func fsMount() {
	out := newEffects()
	r := feed(wire(request()))[0]
	t := &mount.Table{}
	a := mount.NewFS()
	b := mount.NewFS()
	a.Create("a.txt", &model.Meta{Owner: "root", Group: "wheel", Mode: "0644"})
	b.Create("a.txt", &model.Meta{Owner: "root", Group: "wheel", Mode: "0644"})
	t.Mount("/", a)
	t.Mount("/scratch", b)
	t.SetX("/", "a.txt", "tag", r.XVal)
	t.SetX("/scratch", "a.txt", "tag", r.Hint)
	t.Report(out, "/", "a.txt", "tag")
}

// fsMiss sets two attributes by the names that the client sends: the first is one of the attributes, the second is not, and reads both.
func fsMiss() {
	out := newEffects()
	r := feed(wire(request()))[0]
	m := &model.Meta{}
	m.Set(r.Attr, r.Owner)
	m.Set(r.Attr2, r.Mode)
	out.Stat(m.Get(r.Attr))
	out.Stat(m.Get(r.Attr2))
}
