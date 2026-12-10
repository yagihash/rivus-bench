// plug: the plugins: three kinds that write through Out, and two decorators.
use crate::types::{Cfg, Msg, Plugin, Shared};

/// FilePlug writes the text of a message to a path.
pub struct FilePlug {
    out: Shared,
    path: String,
}

impl FilePlug {
    pub fn new(out: Shared, c: &Cfg) -> FilePlug {
        {{probe}}
        FilePlug { out, path: {{layer "pstore"}}c.path.clone() }
    }
}

impl Plugin for FilePlug {
    fn send(&mut self, m: &Msg) {
        {{probe}}
        let f = {{layer "pload"}}self.path.clone();
        self.out.borrow_mut().{{layer "file"}}file(&f, &m.text);
    }
}

/// NetPlug sends the text of a message to an address.
pub struct NetPlug {
    out: Shared,
    addr: String,
}

impl NetPlug {
    pub fn new(out: Shared, c: &Cfg) -> NetPlug {
        {{probe}}
        NetPlug { out, addr: {{layer "astore"}}c.addr.clone() }
    }
}

impl Plugin for NetPlug {
    fn send(&mut self, m: &Msg) {
        {{probe}}
        let a = {{layer "aload"}}self.addr.clone();
        self.out.borrow_mut().{{layer "net"}}net(&a, &m.text);
    }
}

/// DbPlug stores the number of a message.
pub struct DbPlug {
    out: Shared,
}

impl DbPlug {
    pub fn new(out: Shared) -> DbPlug {
        {{probe}}
        DbPlug { out }
    }
}

impl Plugin for DbPlug {
    fn send(&mut self, m: &Msg) {
        {{probe}}
        self.out.borrow_mut().{{layer "db"}}db(m.n, &m.text);
    }
}

/// Logged is a decorator: it logs each message, text and number, with its tag, and passes it on.
pub struct Logged {
    next: Box<dyn Plugin>,
    out: Shared,
    pub tag: String,
}

impl Logged {
    pub fn new(next: Box<dyn Plugin>, out: Shared) -> Logged {
        {{probe}}
        Logged { next, out, tag: String::new() }
    }
}

impl Plugin for Logged {
    fn send(&mut self, m: &Msg) {
        {{probe}}
        let t = {{layer "tload"}}self.tag.clone();
        self.out.borrow_mut().{{layer "log"}}log(&format!("{}:{}/{}", t, m.text, m.n));
        self.next.{{layer "inner"}}send(m);
    }
}

/// Stamp is a decorator that replaces the text of a message by its own.
pub struct Stamp {
    next: Box<dyn Plugin>,
    text: String,
}

impl Stamp {
    pub fn new(next: Box<dyn Plugin>, text: &str) -> Stamp {
        {{probe}}
        Stamp { next, text: text.to_string() }
    }
}

impl Plugin for Stamp {
    fn send(&mut self, m: &Msg) {
        {{probe}}
        self.next.send(&Msg { text: self.text.clone(), n: m.n });
    }
}
