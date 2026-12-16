// mount: the mount table: file systems that are found by the prefix they are mounted at. A file system holds a directory, and a value that
// is set through the table sits six levels down: the table, a mount, its file system, the directory, a node, its attributes and the extended
// attribute.
use crate::model::{Meta, Out};
use crate::node;
use crate::tree::Dir;

/// Fs is a file system: its root directory.
pub struct Fs {
    pub root: Dir,
}

impl Fs {
    /// create makes a file in the root.
    pub fn create(&mut self, name: &str, meta: Meta) {
        {{probe}}
        self.root.add(name, node::new_file(name, "", meta));
    }
}

/// new_fs makes a file system with an empty root.
pub fn new_fs() -> Fs {
    {{probe}}
    Fs { root: Dir::new("/") }
}

/// Mount is a file system and the prefix it is mounted at.
pub struct Mount {
    pub prefix: String,
    pub fs: Fs,
}

/// Table is the mounts in the order they were added.
pub struct Table {
    pub mounts: Vec<Mount>,
}

impl Table {
    pub fn new() -> Table {
        {{probe}}
        Table { mounts: Vec::new() }
    }

    /// mount adds a file system at a prefix.
    pub fn mount(&mut self, prefix: &str, f: Fs) {
        {{probe}}
        self.mounts.push(Mount { prefix: prefix.to_string(), fs: f });
    }

    /// find is the first mount with the prefix, and None when there is none.
    pub fn find(&self, prefix: &str) -> Option<&Mount> {
        {{probe}}
        self.mounts.iter().find(|m| m.prefix == prefix)
    }

    /// set_x sets the extended attribute of the node called name in the file system mounted at the prefix.
    pub fn set_x(&self, prefix: &str, name: &str, key: &str, v: &str) {
        {{probe}}
        let m = self.{{layer "mfs"}}find(prefix).unwrap();
        m.fs.root.open(name).unwrap().meta().borrow().set_x(key, v);
    }

    /// report writes the extended attribute of the node called name in the file system mounted at the prefix.
    pub fn report(&self, out: &mut dyn Out, prefix: &str, name: &str, key: &str) {
        {{probe}}
        let m = self.{{layer "mfr"}}find(prefix).unwrap();
        let v = m.fs.root.open(name).unwrap().meta().borrow().xattr.borrow().get(key).cloned().unwrap_or_default();
        out.{{layer "mro"}}mounts(&(prefix.to_string() + "=" + &v));
    }
}
