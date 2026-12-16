// snap: the snapshot of a file: a copy of its text and a shallow copy of its attributes, which keeps the map of the extended attributes
// that the file has. A write to the file after the snapshot does not change the text of the snapshot.
use crate::model::{Meta, Out};
use crate::node::NodeRef;

/// Inode is the attributes that the snapshot holds.
pub struct Inode {
    pub meta: Meta,
}

/// File is the file of the snapshot.
pub struct File {
    pub inode: Inode,
}

/// Snap is a snapshot: the text at the time and the file.
pub struct Snap {
    body: String,
    pub file: File,
}

impl Snap {
    /// set replaces the attributes of the snapshot by a shallow write of a value.
    pub fn set(&mut self, meta: Meta) {
        {{probe}}
        self.file.inode.meta = meta;
    }

    /// report writes the text of the snapshot and the extended attribute that is called key.
    pub fn report(&self, out: &mut dyn Out, key: &str) {
        {{probe}}
        out.{{layer "snw"}}snap(&self.body);
        out.{{layer "snx"}}snap(&self.file.inode.meta.xattr.borrow().get(key).cloned().unwrap_or_default());
    }
}

/// take makes a snapshot of a node.
pub fn take(n: &NodeRef) -> Snap {
    {{probe}}
    let body = n.{{layer "snb"}}read();
    let meta = n.{{layer "snm"}}meta().borrow().copy();
    Snap { body, file: File { inode: Inode { meta } } }
}
