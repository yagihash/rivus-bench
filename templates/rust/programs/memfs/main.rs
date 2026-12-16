// A small in-memory file system: a tree of directories that hold files and links, hard links that give one node two names, and open
// handles that write through to a node.
use crate::effects::{Effects, Scratch};
use crate::feed::{feed, request, wire};
use crate::handle;
use crate::journal::{self, Record};
use crate::model::{redact, Meta, Out};
use crate::mount;
use crate::node::{self, Node};
use crate::snap;
use crate::tree::{self, Dir};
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
}

/// fs_walk scans a directory of two files for the first, exports nothing else, and reads the first of two records of a journal.
pub fn fs_walk() {
    {{probe}}
    let mut out = Effects::new();
    let r = {{layer "fk"}}feed(wire(&[request()])).remove(0);
    let mut d = Dir::new("/");
    d.{{layer "wla"}}add("a.txt", node::new_file("a.txt", &r.body, Meta::new("root", "wheel", "0644")));
    d.add("b.txt", node::new_file("b.txt", &r.hint, Meta::new("root", "wheel", "0644")));
    {{layer "wsc"}}tree::scan(&d, "a.txt", &mut out);
    let mut jr = journal::new_db();
    jr.{{layer "wj1"}}append(Record { op: "create".to_string(), name: r.name.clone() });
    jr.append(Record { op: "create".to_string(), name: r.other.clone() });
    let rec = jr.{{layer "wjn"}}next();
    out.{{layer "wjo"}}journal(&(rec.op + " " + &rec.name));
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

/// fs_mount mounts two file systems, sets the same extended attribute of a file in each, and reports the one at the root.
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
}

/// fs_miss sets two attributes by the names that the client sends: the first is one of the attributes, the second is not, and reads both.
pub fn fs_miss() {
    {{probe}}
    let mut out = Effects::new();
    let r = {{layer "fx"}}feed(wire(&[request()])).remove(0);
    let mut m = Meta::default();
    m.{{layer "mse"}}set(&r.attr, &r.owner);
    m.set(&r.attr2, &r.mode);
    out.{{layer "mst"}}stat(&m.{{layer "mge"}}get(&r.attr));
    out.stat(&m.get(&r.attr2));
}
