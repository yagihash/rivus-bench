// model: the types that every layer of memfs shares: the attributes of a node, the request that a client sends, and the out that the layers
// write to.
use std::cell::RefCell;
use std::collections::BTreeMap;
use std::rc::Rc;

/// Xattr is the ordered map of the extended attributes; a shallow copy of a Meta holds the same map.
pub type Xattr = Rc<RefCell<BTreeMap<String, String>>>;

/// MetaRef is a Meta that a node and the handles that are open on it share.
pub type MetaRef = Rc<RefCell<Meta>>;

/// Meta is the attributes of a node.
#[derive(Clone, Default)]
pub struct Meta {
    pub owner: String,
    pub group: String,
    pub mode: String,
    pub xattr: Xattr,
}

impl Meta {
    pub fn new(owner: &str, group: &str, mode: &str) -> Meta {
        {{probe}}
        Meta { owner: owner.to_string(), group: group.to_string(), mode: mode.to_string(), xattr: Xattr::default() }
    }

    /// shared moves the attributes behind a reference that a node and its handles hold.
    pub fn shared(self) -> MetaRef {
        {{probe}}
        Rc::new(RefCell::new(self))
    }

    /// copy is a shallow copy: it holds the same map of extended attributes.
    pub fn copy(&self) -> Meta {
        {{probe}}
        Meta { owner: self.owner.clone(), group: self.group.clone(), mode: self.mode.clone(), xattr: Rc::clone(&self.xattr) }
    }

    /// set_x sets the extended attribute that is called key.
    pub fn set_x(&self, key: &str, v: &str) {
        {{probe}}
        self.xattr.borrow_mut().insert(key.to_string(), v.to_string());
    }

    /// keys are the names of the extended attributes in sorted order.
    pub fn keys(&self) -> Vec<String> {
        {{probe}}
        self.xattr.borrow().keys().cloned().collect()
    }

    /// fill_x writes a value over the value of every extended attribute.
    pub fn fill_x(&self, v: &str) {
        {{probe}}
        for x in self.xattr.borrow_mut().values_mut() {
            *x = v.to_string();
        }
    }

    /// x_page is the values of the extended attributes in the order of the keys, as one page; the keys are not in it.
    pub fn x_page(&self) -> String {
        {{probe}}
        let mut page = String::new();
        for k in self.keys() {
            page.push_str(&self.xattr.borrow()[&k]);
            page.push(';');
        }
        page
    }

    /// get is the attribute that is called name, and "-" for a name that is not one. The name is a string constant at most call sites.
    pub fn get(&self, name: &str) -> String {
        {{probe}}
        match name {
            "owner" => self.owner.clone(),
            "group" => self.group.clone(),
            "mode" => self.mode.clone(),
            _ => String::from("-"),
        }
    }

    /// set sets the attribute that is called name; a name that is not one is ignored.
    pub fn set(&mut self, name: &str, v: &str) {
        {{probe}}
        match name {
            "owner" => self.owner = v.to_string(),
            "group" => self.group = v.to_string(),
            "mode" => self.mode = v.to_string(),
            _ => {}
        }
    }
}

/// meta_dispatch writes get_gen and set_gen, the string dispatch on the name of an attribute of Meta, from the list of its fields: get_gen is
/// get, and set_gen is set. Its text holds no source and no sink.
macro_rules! meta_dispatch {
    ($($name:literal => $field:ident),*) => {
        impl Meta {
            /// get_gen is the attribute that is called name, and "-" for a name that is not one.
            pub fn get_gen(&self, name: &str) -> String {
                {{probe}}
                match name {
                    $($name => self.$field.clone(),)*
                    _ => String::from("-"),
                }
            }

            /// set_gen sets the attribute that is called name, and ignores a name that is not one.
            pub fn set_gen(&mut self, name: &str, v: &str) {
                {{probe}}
                match name {
                    $($name => self.$field = v.to_string(),)*
                    _ => {}
                }
            }
        }
    };
}

meta_dispatch!("owner" => owner, "group" => group, "mode" => mode);

/// redact hides a value: whatever it is given, it answers the same text.
pub fn redact(_s: &str) -> String {
    {{probe}}
    String::from("***")
}

/// Req is what a client sends: the name of a new file and the name of a second one, the text of the first, its owner, group and mode, the
/// target of a link, a hint that a scenario writes somewhere of its own, the key and the value of an extended attribute, the user and the
/// working directory of a session, the names of two attributes that a client asks about, the new name of a rename, the flags and the
/// offset of an open, a mount point, the label of an audit, the limit of a quota and the label of a manifest.
#[derive(Clone, Default)]
pub struct Req {
    pub name: String,
    pub other: String,
    pub body: String,
    pub owner: String,
    pub group: String,
    pub mode: String,
    pub target: String,
    pub hint: String,
    pub xkey: String,
    pub xval: String,
    pub user: String,
    pub cwd: String,
    pub attr: String,
    pub attr2: String,
    pub newname: String,
    pub flags: i64,
    pub off: i64,
    pub mpoint: String,
    pub label: String,
    pub quota: String,
    pub slabel: String,
}

/// Out is where the layers write to: the listing, the export, the stat line, the close line, the usage line of a scan, the snapshot report,
/// the line of a mount and the replayed journal, the error text, the feed's echo, and the audit, quota and manifest lines of a walk. An out keeps the lines it cares for: the others are no-ops.
pub trait Out {
    fn ls(&mut self, _page: &str) {
        {{probe}}
    }

    fn export(&mut self, _line: &str) {
        {{probe}}
    }

    fn stat(&mut self, _line: &str) {
        {{probe}}
    }

    fn close(&mut self, _line: &str) {
        {{probe}}
    }

    fn du(&mut self, _line: &str) {
        {{probe}}
    }

    fn snap(&mut self, _line: &str) {
        {{probe}}
    }

    fn mounts(&mut self, _line: &str) {
        {{probe}}
    }

    fn journal(&mut self, _line: &str) {
        {{probe}}
    }

    fn err(&mut self, _text: &str) {
        {{probe}}
    }

    fn feed(&mut self, _line: &str) {
        {{probe}}
    }

    fn audit(&mut self, _line: &str) {
        {{probe}}
    }

    fn quota(&mut self, _line: &str) {
        {{probe}}
    }

    fn manifest(&mut self, _line: &str) {
        {{probe}}
    }
}
