// A small in-memory file system: a tree of directories that hold files and links, hard links that give one node two names, and open
// handles that write through to a node.
use crate::effects::{Effects, Scratch};
use crate::feed::{feed, request, wire};
use crate::handle;
use crate::model::{redact, Meta, Out};
use crate::node::{self, Node};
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
/// file to the scratch out, opens the first file to set its owner and group and closes it, and states an attribute that is set by name.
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
