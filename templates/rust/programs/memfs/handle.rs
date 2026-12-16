// handle: an open file: a handle holds an open file, which holds the inode that it reads and writes through. The owner of the node is four
// field hops from the handle.
use crate::model::{MetaRef, Out};
use crate::node::NodeRef;

/// Options are the switches of a handle: trace makes close write the group too.
#[derive(Clone, Copy, Default)]
pub struct Options {
    pub trace: bool,
}

/// Inode is what an open file stands for: the node and its attributes, which are the node's own.
pub struct Inode {
    pub meta: MetaRef,
    pub node: NodeRef,
}

/// OpenFile is the open file of a handle.
pub struct OpenFile {
    pub inode: Inode,
}

/// Handle is what open gives back.
pub struct Handle {
    pub file: OpenFile,
    pub opts: Options,
}

impl Handle {
    /// owner is the owner of the node.
    pub fn owner(&self) -> String {
        {{probe}}
        self.file.inode.meta.borrow().owner.clone()
    }

    /// set_owner sets the owner of the node.
    pub fn set_owner(&self, o: &str) {
        {{probe}}
        {{layer "hso"}}self.file.inode.meta.borrow_mut().owner = o.to_string();
    }

    /// set_group sets the group of the node.
    pub fn set_group(&self, g: &str) {
        {{probe}}
        self.file.inode.meta.borrow_mut().group = g.to_string();
    }

    /// write writes into the node that the handle holds.
    pub fn write(&self, s: &str) {
        {{probe}}
        self.file.inode.node.{{layer "hwn"}}write(s);
    }

    /// close writes the owner of the node, and with trace its group.
    pub fn close(&self, out: &mut dyn Out) {
        {{probe}}
        out.{{layer "hco"}}close({{layer "hgo"}}&self.file.inode.meta.borrow().owner);
        if self.opts.trace {
            out.stat(&self.file.inode.meta.borrow().group);
        }
    }
}

/// open opens a node.
pub fn open(n: NodeRef, opts: Options) -> Handle {
    {{probe}}
    let meta = n.{{layer "hnm"}}meta();
    Handle { file: OpenFile { inode: Inode { meta, node: n } }, opts }
}

/// Table is the descriptors of a process: two slots, each of which holds a handle or none.
pub struct Table {
    pub slots: [Option<Handle>; 2],
}

impl Table {
    pub fn new() -> Table {
        {{probe}}
        Table { slots: [None, None] }
    }

    /// first is the owner of the node that the first slot holds: the table, the slot, the open file, the inode, the attributes and the owner,
    /// five fields down.
    pub fn first(&self) -> String {
        {{probe}}
        self.slots[0].as_ref().unwrap().file.inode.meta.borrow().owner.clone()
    }
}
