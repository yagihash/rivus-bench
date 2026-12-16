// node: the interface of the things that a file system holds, and two of them: a file and a link. The third, the directory, is in tree.rs,
// which holds the entries.
use crate::model::{Meta, MetaRef};
use std::cell::RefCell;
use std::rc::Rc;

/// Node is a thing in the file system: it has a name, a text that is read and written, and attributes.
pub trait Node {
    fn name(&self) -> String;
    fn read(&self) -> String;
    fn write(&self, s: &str);
    fn meta(&self) -> MetaRef;
}

/// NodeRef is a node that two names, or a name and an open handle, hold.
pub type NodeRef = Rc<dyn Node>;

/// File is a file: its text is its body.
pub struct File {
    name: String,
    body: RefCell<String>,
    meta: MetaRef,
}

impl File {
    pub fn new(name: &str, body: &str, meta: MetaRef) -> File {
        {{probe}}
        File { name: name.to_string(), body: RefCell::new(body.to_string()), meta }
    }
}

impl Node for File {
    fn name(&self) -> String {
        {{probe}}
        self.name.clone()
    }

    fn read(&self) -> String {
        {{probe}}
        self.body.borrow().clone()
    }

    fn write(&self, s: &str) {
        {{probe}}
        *self.body.borrow_mut() = s.to_string();
    }

    fn meta(&self) -> MetaRef {
        {{probe}}
        Rc::clone(&self.meta)
    }
}

/// new_file makes a file with its attributes.
pub fn new_file(name: &str, body: &str, meta: Meta) -> NodeRef {
    {{probe}}
    Rc::new(File::new(name, body, meta.shared()))
}

/// Link is a symbolic link: reading it gives its target, and writing it changes nothing.
pub struct Link {
    name: String,
    target: String,
    meta: MetaRef,
}

impl Link {
    pub fn new(name: &str, target: &str) -> Link {
        {{probe}}
        Link { name: name.to_string(), target: target.to_string(), meta: Meta::new("root", "wheel", "0777").shared() }
    }
}

impl Node for Link {
    fn name(&self) -> String {
        {{probe}}
        self.name.clone()
    }

    fn read(&self) -> String {
        {{probe}}
        self.target.clone()
    }

    fn write(&self, _s: &str) {
        {{probe}}
    }

    fn meta(&self) -> MetaRef {
        {{probe}}
        Rc::clone(&self.meta)
    }
}

/// new_link makes a link to the target.
pub fn new_link(name: &str, target: &str) -> NodeRef {
    {{probe}}
    Rc::new(Link::new(name, target))
}
