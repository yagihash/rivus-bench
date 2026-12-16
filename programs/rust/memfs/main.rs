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
    
    let mut out = Effects::new();
    let r = feed(wire(&[request()])).remove(0);
    let mut root = Dir::new("/");
    let mine = Meta { owner: r.owner.clone(), group: r.group.clone(), mode: "0644".to_string(), ..Meta::default() };
    root.add(&r.name, node::new_file(&r.name, &r.body, mine));
    root.add(&r.other, node::new_file(&r.other, "x", Meta::new("root", "wheel", "0600")));
    root.add("lnk", node::new_link("lnk", &r.target));
    tree::ls(&root, &mut out);
    tree::head(&root, &mut out);
    let file = root.open(&r.name).unwrap();
    out.export(&file.read());
    let lnk = root.open("lnk").unwrap();
    out.stat(&lnk.read());
    let mut m = Meta::default();
    m.set_gen("owner", &r.owner);
    m.set_gen("mode", &r.mode);
    out.stat(&m.get_gen("owner"));
}

/// fs_write fills the two files of the root with a text, exports the second one, fills a scratch directory twice and exports its first
/// file to the scratch out, opens the first file to set its owner and group and closes it, and states an attribute that is set by name.
pub fn fs_write() {
    
    let mut out = Effects::new();
    let mut tmp = Scratch::new();
    let r = feed(wire(&[request()])).remove(0);
    let mut root = Dir::new("/");
    let a = node::new_file("a.txt", "", Meta::new("root", "wheel", "0644"));
    root.add("a.txt", Rc::clone(&a));
    root.add("b.txt", node::new_file("b.txt", "", Meta::new("root", "wheel", "0644")));
    root.fill(&r.body);
    let es = root.entries();
    out.export(&es[1].node.read());
    let mut cp = Dir::new("tmp");
    cp.add("d.txt", node::new_file("d.txt", "", Meta::new("root", "wheel", "0644")));
    cp.fill(&r.hint);
    cp.fill("clean");
    let cs = cp.entries();
    tmp.export(&cs[0].node.read());
    let h = handle::open(a, handle::Options::default());
    h.set_owner(&r.owner);
    h.set_group(&r.group);
    h.close(&mut out);
    let mut m = Meta::default();
    m.set("owner", &r.owner);
    m.set("mode", &r.mode);
    out.stat(&m.get("owner"));
}

/// fs_link makes a hard link to a file and writes through it, opens the file and writes through the handle, and reads the file back through
/// its first name each time. A scratch copy of the same file is never written. The handle's trace switch is off.
pub fn fs_link() {
    
    let mut out = Effects::new();
    let mut tmp = Scratch::new();
    let r = feed(wire(&[request()])).remove(0);
    let mut root = Dir::new("/");
    root.add("a", node::new_file("a", "", Meta::new("root", "wheel", "0644")));
    root.link("b", "a");
    let b = root.open("b").unwrap();
    b.write(&r.hint);
    let a = root.open("a").unwrap();
    out.export(&a.read());
    let h = handle::open(Rc::clone(&a), handle::Options::default());
    h.write(&r.body);
    out.export(&a.read());
    h.set_group(&r.group);
    h.close(&mut out);
    out.export(&tree::join("/", &r.name));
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
