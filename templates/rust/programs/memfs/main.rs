// A small in-memory file system: a tree of directories that hold files and links, hard links that give one node two names, and open
// handles that write through to a node.
use crate::effects::{Effects, Scratch};
use crate::feed::{feed, request, wire};
use crate::handle;
use crate::journal::{self, Record};
use crate::model::{redact, Meta, Out, Req};
use crate::mount;
use crate::node::{self, Node, NodeRef};
use crate::report::{self, OutRef};
use crate::snap;
use crate::tree::{self, Dir, Entry, Visit};
use std::cell::RefCell;
use std::rc::Rc;

/// fs_create creates a file, a second one and a link in the root, lists the root, exports its first name and the text of the file, and
/// states the link and an attribute of a node that is set by the name of the attribute.
pub fn fs_create() {
    {{probe}}
    let mut out = Effects::new();
    let r = {{layer "fc"}}feed(wire(&[request()])).remove(0);
    let mut root = Dir::new("/");
    let mine = Meta { owner: r.owner.clone(), group: r.group.clone(), mode: "0644".to_string(), ..Meta::default() };
    root.{{layer "cadd"}}add(&r.name, {{layer "cnf"}}node::new_file(&r.name, &r.body, mine));
    root.add(&r.other, node::new_file(&r.other, "x", Meta::new("root", "wheel", "0600")));
    root.{{layer "cadl"}}add("lnk", {{layer "cnl"}}node::new_link("lnk", &r.target));
    {{layer "cls"}}tree::ls(&root, &mut out);
    {{layer "chd"}}tree::head(&root, &mut out);
    let file = root.open(&r.name).unwrap();
    out.{{layer "cex"}}export(&file.{{layer "crd"}}read());
    let lnk = root.open("lnk").unwrap();
    out.{{layer "cst"}}stat(&lnk.{{layer "clr"}}read());
    let mut m = Meta::default();
    m.{{layer "csg"}}set_gen("owner", &r.owner);
    m.set_gen("mode", &r.mode);
    out.{{layer "cst2"}}stat(&m.{{layer "cgg"}}get_gen("owner"));
}

/// fs_write fills the two files of the root with a text, exports the second one, fills a scratch directory twice and exports its first
/// file to the scratch out, opens the first file to set its owner and group and closes it, states an attribute that is set by name, exports
/// a group that is set by a generated dispatch, and replays a journal in a database and one in memory.
pub fn fs_write() {
    {{probe}}
    let mut out = Effects::new();
    let mut tmp = Scratch::new();
    let r = {{layer "fw"}}feed(wire(&[request()])).remove(0);
    let mut root = Dir::new("/");
    let a = node::new_file("a.txt", "", Meta::new("root", "wheel", "0644"));
    root.add("a.txt", Rc::clone(&a));
    root.add("b.txt", node::new_file("b.txt", "", Meta::new("root", "wheel", "0644")));
    root.{{layer "wfl"}}fill(&r.body);
    let es = root.entries();
    out.{{layer "wex"}}export(&es[1].node.{{layer "wrd"}}read());
    let mut cp = Dir::new("tmp");
    cp.add("d.txt", node::new_file("d.txt", "", Meta::new("root", "wheel", "0644")));
    cp.fill(&r.hint);
    cp.fill("clean");
    let cs = cp.entries();
    tmp.export(&cs[0].node.read());
    let h = handle::open(a, handle::Options::default());
    h.{{layer "wso"}}set_owner(&r.owner);
    h.set_group(&r.group);
    h.{{layer "wcl"}}close(&mut out);
    let mut m = Meta::default();
    m.{{layer "wset"}}set("owner", &r.owner);
    m.set("mode", &r.mode);
    out.{{layer "wst"}}stat(&m.{{layer "wget"}}get("owner"));
    let mut g = Meta::default();
    g.{{layer "wsg"}}set_gen("group", &r.group);
    g.set_gen("grp2", &r.xkey);
    out.{{layer "wex2"}}export(&g.{{layer "wgg"}}get_gen("group"));
    let mut jr = journal::new_db();
    jr.{{layer "wja"}}append(Record { op: "create".to_string(), name: r.name.clone() });
    jr.{{layer "wjr"}}replay(&mut out);
    let mut mj = journal::new_mem();
    mj.append(Record { op: "tmp".to_string(), name: "scratch".to_string() });
    mj.replay(&mut tmp);
}

/// fs_link makes a hard link to a file and writes through it, opens the file and writes through the handle, and reads the file back through
/// its first name each time. A scratch copy of the same file is never written. The handle's trace switch is off.
pub fn fs_link() {
    {{probe}}
    let mut out = Effects::new();
    let mut tmp = Scratch::new();
    let r = {{layer "fl"}}feed(wire(&[request()])).remove(0);
    let mut root = Dir::new("/");
    root.add("a", node::new_file("a", "", Meta::new("root", "wheel", "0644")));
    root.link("b", "a");
    let b = root.open("b").unwrap();
    b.{{layer "lbw"}}write(&r.hint);
    let a = root.open("a").unwrap();
    out.{{layer "lex1"}}export(&a.{{layer "lrd1"}}read());
    let h = handle::open(Rc::clone(&a), handle::Options::default());
    h.{{layer "lhw"}}write(&r.body);
    out.{{layer "lex2"}}export(&a.{{layer "lrd2"}}read());
    h.set_group(&r.group);
    h.close(&mut out);
    out.{{layer "lex3"}}export(&{{layer "ljn"}}tree::join("/", &r.name));
    out.stat(&tree::join("/", "etc"));
    out.stat(&redact(&r.mode));
    let meta = a.meta();
    meta.borrow_mut().mode = r.other.clone();
    meta.borrow_mut().mode = "0644".to_string();
    out.stat(&meta.borrow().mode);
    let mut cp = Dir::new("copy");
    cp.add("a", node::new_file("a", "", Meta::new("root", "wheel", "0644")));
    let c = cp.open("a").unwrap();
    tmp.export(&c.read());
}

/// fs_stat writes a value over the extended attributes of a node and states them, and sets the owner of two handles in the slots of a
/// table, and closes the first.
pub fn fs_stat() {
    {{probe}}
    let mut out = Effects::new();
    let r = {{layer "fs"}}feed(wire(&[request()])).remove(0);
    let m = Meta::default();
    m.set_x(&r.xkey, "a");
    m.set_x("zz", "b");
    m.{{layer "sfx"}}fill_x(&r.xval);
    out.{{layer "sst"}}stat(&m.{{layer "sxp"}}x_page());
    let mut tbl = handle::Table::new();
    tbl.slots[0] = Some(handle::open(node::new_file("a", "", Meta::new("root", "wheel", "0644")), handle::Options::default()));
    tbl.slots[1] = Some(handle::open(node::new_file("b", "", Meta::new("root", "wheel", "0644")), handle::Options::default()));
    tbl.slots[0].as_ref().unwrap().{{layer "sso"}}set_owner(&r.user);
    tbl.slots[1].as_ref().unwrap().set_owner(&r.cwd);
    tbl.slots[0].as_ref().unwrap().{{layer "ssc"}}close(&mut out);
    let mut tmp = Scratch::new();
    let m2 = Meta::default();
    m2.set_x("a", "1");
    tmp.export(&m2.x_page());
    let mut tbl2 = handle::Table::new();
    tbl2.slots[0] = Some(handle::open(node::new_file("c", "", meta()), handle::Options::default()));
    tmp.export(&tbl2.first());
}

/// fs_walk scans a directory of three files for the first, reads the first of two records of a journal, and walks the directory through
/// three pipelines of closures: four stacked, a list of stages of which one is picked, and a maker that returns closures five levels down.
/// The second pipeline of four, the second stage and the second maker are built and never called.
pub fn fs_walk() {
    {{probe}}
    let out: OutRef = Rc::new(RefCell::new(Effects::new()));
    let r = {{layer "fk"}}feed(wire(&[request()])).remove(0);
    let mut d = Dir::new("/");
    d.{{layer "wla"}}add("a.txt", node::new_file("a.txt", &r.body, Meta::new("root", "wheel", "0644")));
    d.add("b.txt", node::new_file("b.txt", &r.hint, Meta::new("root", "wheel", "0644")));
    {{layer "wsc"}}tree::scan(&d, "a.txt", &mut *out.borrow_mut());
    d.add("c.txt", node::new_file("c.txt", &r.xval, meta()));
    let mut jr = journal::new_db();
    jr.{{layer "wj1"}}append(Record { op: "create".to_string(), name: r.name.clone() });
    jr.append(Record { op: "create".to_string(), name: r.other.clone() });
    let rec = jr.{{layer "wjn"}}next();
    out.borrow_mut().{{layer "wjo"}}journal(&(rec.op + " " + &rec.name));
    out.borrow_mut().journal(&redact(&r.xkey));
    let n = Rc::new(RefCell::new(report::Counter::default()));
    let base: Visit = Rc::new(|_e: &Entry| {
        {{probe}}
    });
    let v1 = {{layer "pb1"}}report::build(Rc::clone(&base), vec![report::filter(), report::count(Rc::clone(&n)), report::gate("zz"), report::label(Rc::clone(&out), &r.label)]);
    let _v2 = report::build(Rc::clone(&base), vec![report::filter(), report::count(Rc::clone(&n)), report::gate("zz"), report::label(Rc::clone(&out), &r.cwd)]);
    {{layer "pw1"}}tree::walk(&d, &v1);
    let sa = report::quota_stage(Rc::clone(&out), report::Quota { limit: r.quota.clone() });
    let sb = report::quota_stage(Rc::clone(&out), report::Quota { limit: r.xkey.clone() });
    let mut stages = vec![sa, sb];
    let v3 = {{layer "pb3"}}report::build(Rc::clone(&base), vec![stages.remove(0).apply]);
    {{layer "pw3"}}tree::walk(&d, &v3);
    let c1 = {{layer "pm"}}report::manifest(&r.slabel);
    let c2 = c1("a");
    let c3 = c2("b");
    let c4 = c3("c");
    let c5 = c4("d");
    {{layer "pmc"}}c5(&mut *out.borrow_mut());
    let _other = report::manifest(&r.other);
}

/// fs_snap snapshots a file whose text is a hint, writes the file afterwards, replaces the attributes of the snapshot by a value that holds
/// an extended attribute and the group, and reports the snapshot.
pub fn fs_snap() {
    {{probe}}
    let mut out = Effects::new();
    let r = {{layer "fn"}}feed(wire(&[request()])).remove(0);
    let fm = Meta::new("root", "wheel", "0644");
    fm.set_x("k", "init");
    let f = node::new_file("a.txt", "", fm);
    f.write(&r.hint);
    let mut sn = {{layer "snt"}}snap::take(&f);
    f.write(&r.body);
    let m = Meta { group: r.group.clone(), ..Meta::default() };
    m.set_x("k", &r.xval);
    sn.{{layer "sns"}}set(m);
    sn.{{layer "snr"}}report(&mut out, "k");
}

/// fs_mount mounts two file systems, sets the same extended attribute of a file in each, and reports the one at the root. A third is
/// mounted at a point that the client sends, and a value that is replaced, and one that is written after its report, are reported too.
pub fn fs_mount() {
    {{probe}}
    let mut out = Effects::new();
    let r = {{layer "fm"}}feed(wire(&[request()])).remove(0);
    let mut t = mount::Table::new();
    let mut a = mount::new_fs();
    let mut b = mount::new_fs();
    a.create("a.txt", Meta::new("root", "wheel", "0644"));
    b.create("a.txt", Meta::new("root", "wheel", "0644"));
    t.mount("/", a);
    t.mount("/scratch", b);
    t.{{layer "msx"}}set_x("/", "a.txt", "tag", &r.xval);
    t.set_x("/scratch", "a.txt", "tag", &r.hint);
    t.{{layer "mrp"}}report(&mut out, "/", "a.txt", "tag");
    let mut c = mount::new_fs();
    c.create("a.txt", meta());
    t.mount(&r.mpoint, c);
    t.{{layer "mrp2"}}report(&mut out, &r.mpoint, "a.txt", "tag");
    t.set_x("/", "a.txt", "tmp", &r.user);
    if t.find("/").is_some() {
        t.set_x("/", "a.txt", "tmp", "x");
    }
    t.report(&mut out, "/", "a.txt", "tmp");
    t.report(&mut out, "/", "a.txt", "late");
    if t.find("/").is_some() {
        t.set_x("/", "a.txt", "late", &r.cwd);
    }
}

/// fs_miss sets two attributes by the names that the client sends: the first is one of the attributes, the second is not, and reads both. A
/// group is replaced before it is read, and note writes fields of the request to the sinks that no other scenario gives them.
pub fn fs_miss() {
    {{probe}}
    let mut out = Effects::new();
    let r = {{layer "fx"}}feed(wire(&[request()])).remove(0);
    let mut m = Meta::default();
    m.{{layer "mse"}}set(&r.attr, &r.owner);
    m.set(&r.attr2, &r.mode);
    out.{{layer "mst"}}stat(&m.{{layer "mge"}}get(&r.attr));
    out.stat(&m.get(&r.attr2));
    if !m.xattr.borrow().is_empty() {
        out.stat(&r.xkey);
    }
    m.set("group", &r.group);
    m.set("group", "wheel");
    out.stat(&m.get("group"));
    {{layer "nt"}}note(&mut out, &r);
}

fn meta() -> Meta {
    {{probe}}
    Meta::new("root", "wheel", "0644")
}

/// serve adds the file of a request to a root of its own and exports its name, its text and its hint.
fn serve(out: &mut dyn Out, q: &Req) {
    {{probe}}
    let mut root = Dir::new("/");
    root.add(&q.name, node::new_file(&q.name, &q.body, meta()));
    {{layer "svh"}}tree::head(&root, out);
    let f = root.open(&q.name).unwrap();
    out.{{layer "svx"}}export(&f.{{layer "svr"}}read());
    out.{{layer "svq"}}export(&q.hint);
}

fn mk(s: &str) -> Box<dyn Fn() -> String> {
    {{probe}}
    let s = s.to_string();
    Box::new(move || {
        {{probe}}
        s.clone()
    })
}

/// fs_rename renames a file and writes the rename, states the flags that a client sends and an offset that the file's mode overwrites,
/// looks a name up twice, joins paths, reads two nodes through the interface, serves two requests, opens two handles and calls the
/// closures that a maker returns. A scratch copy of the root is never renamed.
pub fn fs_rename() {
    {{probe}}
    let mut out = Effects::new();
    let mut tmp = Scratch::new();
    let r = {{layer "fr"}}feed(wire(&[request()])).remove(0);
    let mut root = Dir::new("/");
    let a = node::new_file("a", "", meta());
    root.add("a", Rc::clone(&a));
    root.add("b", node::new_file("b", "", meta()));
    let mut cp = Dir::new("/");
    cp.add("a", node::new_file("a", "", meta()));
    let line = {{layer "rrn"}}tree::rename(&mut root, "a", &r.newname);
    out.{{layer "rfd"}}feed(&line);
    {{layer "rhd"}}tree::head(&root, &mut out);
    out.feed(&tree::rename(&mut root, "zz", &r.hint));
    tree::head(&cp, &mut tmp);
    let mut m1 = Meta::default();
    m1.{{layer "rms"}}set("mode", &r.flags.to_string());
    out.{{layer "rst"}}stat(&m1.{{layer "rmg"}}get("mode"));
    let mut m2 = Meta::default();
    m2.set("mode", &r.off.to_string());
    if !root.entries().is_empty() {
        m2.set("mode", "0600");
    }
    out.stat(&m2.get("mode"));
    let mut s = r.off.to_string();
    if root.open("b").is_some() {
        s = redact(&s);
    }
    out.feed(&s);
    {{layer "rlk"}}tree::lookup(&root, "zz", &r.cwd, &mut out);
    tree::lookup(&root, "b", &r.target, &mut out);
    let p1 = {{layer "rj1"}}tree::join(&r.cwd, "x");
    let p2 = tree::join("/", "y");
    out.{{layer "rf8"}}feed(&p1);
    out.du(&p2);
    let p3 = {{layer "rj3"}}tree::join(&r.user, "u");
    let p4 = tree::join("/", "v");
    out.{{layer "rf14"}}feed(&p3);
    out.stat(&p4);
    let c = root.open("b").unwrap();
    let before = c.read();
    c.write(&r.newname);
    out.du(&before);
    let l = node::new_link("l", &r.target);
    let f = node::new_file("f", &r.body, meta());
    let ns: Vec<NodeRef> = vec![f, l];
    out.{{layer "rf10"}}feed(&ns[0].{{layer "rn0"}}read());
    ns[1].write(&r.xval);
    out.{{layer "rdu"}}du(&ns[1].{{layer "rn1"}}read());
    {{layer "rsv"}}serve(&mut out, &r);
    serve(&mut tmp, &Req { name: "n2".to_string(), body: "b2".to_string(), hint: "h2".to_string(), ..Req::default() });
    let ha = handle::open(a, handle::Options::default());
    let cn = cp.open("a").unwrap();
    let hb = handle::open(cn, handle::Options::default());
    ha.{{layer "rho"}}set_owner(&r.owner);
    ha.{{layer "rhc"}}close(&mut out);
    tmp.export(&hb.owner());
    let k1 = mk(&r.owner);
    let _k2 = mk(&r.mode);
    let _k3 = mk(&r.group);
    let v = {{layer "rk1"}}k1();
    out.{{layer "rdk"}}du(&v);
}

/// note writes fields of a request to the lines of an out.
fn note(out: &mut dyn Out, q: &Req) {
    {{probe}}
    out.{{layer "n1"}}feed(&q.xkey);
    out.{{layer "n2"}}feed(&q.xval);
    out.{{layer "n3"}}feed(&q.label);
    out.{{layer "n4"}}err(&q.quota);
    out.{{layer "n5"}}err(&q.owner);
    out.{{layer "n6"}}du(&q.slabel);
    out.{{layer "n7"}}du(&q.name);
    out.{{layer "n8"}}journal(&q.body);
    out.{{layer "n9"}}journal(&q.mpoint);
    out.{{layer "n10"}}snap(&q.target);
    out.{{layer "n11"}}mounts(&q.name);
    out.{{layer "n12"}}mounts(&q.group);
}
