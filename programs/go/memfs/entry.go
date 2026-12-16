package main

import (
	"strconv"

	"github.com/yagihash/rivus-bench/programs/go/memfs/handle"
	"github.com/yagihash/rivus-bench/programs/go/memfs/journal"
	"github.com/yagihash/rivus-bench/programs/go/memfs/model"
	"github.com/yagihash/rivus-bench/programs/go/memfs/mount"
	"github.com/yagihash/rivus-bench/programs/go/memfs/node"
	"github.com/yagihash/rivus-bench/programs/go/memfs/report"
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
	tmp := newScratch()
	m2 := &model.Meta{}
	m2.SetX("a", "1")
	tmp.Export(m2.XPage())
	tbl2 := &handle.Table{}
	tbl2.Slots[0] = handle.Open(node.NewFile("c", "", meta()), handle.Options{})
	tmp.Export(tbl2.First())
}

// fsWalk scans a directory of three files for the first, reads the first of two records of a journal, and walks the directory through
// three pipelines of closures: four stacked, a list of stages of which one is picked, and a maker that returns closures five levels down.
// The second pipeline of four, the second stage and the second maker are built and never called.
func fsWalk() {
	out := newEffects()
	r := feed(wire(request()))[0]
	d := tree.NewDir("/")
	d.Add("a.txt", node.NewFile("a.txt", r.Body, &model.Meta{Owner: "root", Group: "wheel", Mode: "0644"}))
	d.Add("b.txt", node.NewFile("b.txt", r.Hint, &model.Meta{Owner: "root", Group: "wheel", Mode: "0644"}))
	tree.Scan(d, "a.txt", out)
	d.Add("c.txt", node.NewFile("c.txt", r.XVal, meta()))
	jr := journal.NewDB()
	jr.Append(journal.Record{Op: "create", Name: r.Name})
	jr.Append(journal.Record{Op: "create", Name: r.Other})
	rec := jr.Next()
	out.Journal(rec.Op + " " + rec.Name)
	out.Journal(model.Redact(r.XKey))
	n := 0
	base := func(e tree.Entry) {
	}
	v1 := report.Build(base, []report.Decorator{report.Filter(), report.Count(&n), report.Gate("zz"), report.Label(out, r.Label)})
	v2 := report.Build(base, []report.Decorator{report.Filter(), report.Count(&n), report.Gate("zz"), report.Label(out, r.Cwd)})
	tree.Walk(d, v1)
	sa := report.QuotaStage(out, report.Quota{Limit: r.Quota})
	sb := report.QuotaStage(out, report.Quota{Limit: r.XKey})
	stages := []report.Stage{sa, sb}
	v3 := report.Build(base, []report.Decorator{stages[0].Apply})
	tree.Walk(d, v3)
	c1 := report.Manifest(r.SLabel)
	c2 := c1("a")
	c3 := c2("b")
	c4 := c3("c")
	c5 := c4("d")
	c5(out)
	other := report.Manifest(r.Other)
	_, _ = v2, other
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

// fsMount mounts two file systems, sets the same extended attribute of a file in each, and reports the one at the root. A third is
// mounted at a point that the client sends, and a value that is replaced, and one that is written after its report, are reported too.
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
	c := mount.NewFS()
	c.Create("a.txt", meta())
	t.Mount(r.MPoint, c)
	t.Report(out, r.MPoint, "a.txt", "tag")
	t.SetX("/", "a.txt", "tmp", r.User)
	if t.Find("/") != nil {
		t.SetX("/", "a.txt", "tmp", "x")
	}
	t.Report(out, "/", "a.txt", "tmp")
	t.Report(out, "/", "a.txt", "late")
	if t.Find("/") != nil {
		t.SetX("/", "a.txt", "late", r.Cwd)
	}
}

// fsMiss sets two attributes by the names that the client sends: the first is one of the attributes, the second is not, and reads both. A
// group is replaced before it is read, and note writes fields of the request to the sinks that no other scenario gives them.
func fsMiss() {
	out := newEffects()
	r := feed(wire(request()))[0]
	m := &model.Meta{}
	m.Set(r.Attr, r.Owner)
	m.Set(r.Attr2, r.Mode)
	out.Stat(m.Get(r.Attr))
	out.Stat(m.Get(r.Attr2))
	if len(m.XAttr) > 0 {
		out.Stat(r.XKey)
	}
	m.Set("group", r.Group)
	m.Set("group", "wheel")
	out.Stat(m.Get("group"))
	note(out, r)
}

func meta() *model.Meta {
	return &model.Meta{Owner: "root", Group: "wheel", Mode: "0644"}
}

// serve adds the file of a request to a root of its own and exports its name, its text and its hint.
func serve(out model.Out, q model.Req) {
	root := tree.NewDir("/")
	root.Add(q.Name, node.NewFile(q.Name, q.Body, meta()))
	tree.Head(root, out)
	f := root.Open(q.Name)
	out.Export(f.Read())
	out.Export(q.Hint)
}

// fsRename renames a file and writes the rename, states the flags that a client sends and an offset that the file's mode overwrites,
// looks a name up twice, joins paths, reads two nodes through the interface, serves two requests, opens two handles and calls the
// closures that a maker returns. A scratch copy of the root is never renamed.
func fsRename() {
	out, tmp := newEffects(), newScratch()
	r := feed(wire(request()))[0]
	root := tree.NewDir("/")
	a := node.NewFile("a", "", meta())
	root.Add("a", a)
	root.Add("b", node.NewFile("b", "", meta()))
	cp := tree.NewDir("/")
	cp.Add("a", node.NewFile("a", "", meta()))
	line := tree.Rename(root, "a", r.NewName)
	out.Feed(line)
	tree.Head(root, out)
	out.Feed(tree.Rename(root, "zz", r.Hint))
	tree.Head(cp, tmp)
	m1 := &model.Meta{}
	m1.Set("mode", strconv.Itoa(r.Flags))
	out.Stat(m1.Get("mode"))
	m2 := &model.Meta{}
	m2.Set("mode", strconv.Itoa(r.Off))
	if len(root.Entries()) > 0 {
		m2.Set("mode", "0600")
	}
	out.Stat(m2.Get("mode"))
	s := strconv.Itoa(r.Off)
	if root.Open("b") != nil {
		s = model.Redact(s)
	}
	out.Feed(s)
	tree.Lookup(root, "zz", r.Cwd, out)
	tree.Lookup(root, "b", r.Target, out)
	p1 := tree.Join(r.Cwd, "x")
	p2 := tree.Join("/", "y")
	out.Feed(p1)
	out.Du(p2)
	p3 := tree.Join(r.User, "u")
	p4 := tree.Join("/", "v")
	out.Feed(p3)
	out.Stat(p4)
	c := root.Open("b")
	before := c.Read()
	c.Write(r.NewName)
	out.Du(before)
	l := node.NewLink("l", r.Target)
	f := node.NewFile("f", r.Body, meta())
	ns := []node.Node{f, l}
	out.Feed(ns[0].Read())
	ns[1].Write(r.XVal)
	out.Du(ns[1].Read())
	serve(out, r)
	serve(tmp, model.Req{Name: "n2", Body: "b2", Hint: "h2"})
	ha := handle.Open(a, handle.Options{})
	cn := cp.Open("a")
	hb := handle.Open(cn, handle.Options{})
	ha.SetOwner(r.Owner)
	ha.Close(out)
	tmp.Export(hb.Owner())
	mk := func(s string) func() string {
		return func() string {
			return s
		}
	}
	k1 := mk(r.Owner)
	k2 := mk(r.Mode)
	k3 := mk(r.Group)
	v := k1()
	out.Du(v)
	_, _ = k2, k3
}

// note writes fields of a request to the lines of an out.
func note(out model.Out, q model.Req) {
	out.Feed(q.XKey)
	out.Feed(q.XVal)
	out.Feed(q.Label)
	out.Err(q.Quota)
	out.Err(q.Owner)
	out.Du(q.SLabel)
	out.Du(q.Name)
	out.Journal(q.Body)
	out.Journal(q.MPoint)
	out.Snap(q.Target)
	out.Mounts(q.Name)
	out.Mounts(q.Group)
}
