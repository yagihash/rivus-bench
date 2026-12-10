// plug: the plugins: three kinds that write through Out, and two decorators.
use crate::types::{Cfg, Msg, Plugin, Shared};

/// FilePlug writes the text of a message to a path.
pub struct FilePlug {
    out: Shared,
    path: String,
}

impl FilePlug {
    pub fn new(out: Shared, c: &Cfg) -> FilePlug {
        
        FilePlug { out, path: c.path.clone() }
    }
}

impl Plugin for FilePlug {
    fn send(&mut self, m: &Msg) {
        
        let f = self.path.clone();
        self.out.borrow_mut().file(&f, &m.text);
    }
}

/// NetPlug sends the text of a message to an address.
pub struct NetPlug {
    out: Shared,
    addr: String,
}

impl NetPlug {
    pub fn new(out: Shared, c: &Cfg) -> NetPlug {
        
        NetPlug { out, addr: c.addr.clone() }
    }
}

impl Plugin for NetPlug {
    fn send(&mut self, m: &Msg) {
        
        let a = self.addr.clone();
        self.out.borrow_mut().net(&a, &m.text);
    }
}

/// DbPlug stores the number of a message.
pub struct DbPlug {
    out: Shared,
}

impl DbPlug {
    pub fn new(out: Shared) -> DbPlug {
        
        DbPlug { out }
    }
}

impl Plugin for DbPlug {
    fn send(&mut self, m: &Msg) {
        
        self.out.borrow_mut().db(m.n, &m.text);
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
        
        Logged { next, out, tag: String::new() }
    }
}

impl Plugin for Logged {
    fn send(&mut self, m: &Msg) {
        
        let t = self.tag.clone();
        self.out.borrow_mut().log(&format!("{}:{}/{}", t, m.text, m.n));
        self.next.send(m);
    }
}

/// Stamp is a decorator that replaces the text of a message by its own.
pub struct Stamp {
    next: Box<dyn Plugin>,
    text: String,
}

impl Stamp {
    pub fn new(next: Box<dyn Plugin>, text: &str) -> Stamp {
        
        Stamp { next, text: text.to_string() }
    }
}

impl Plugin for Stamp {
    fn send(&mut self, m: &Msg) {
        
        self.next.send(&Msg { text: self.text.clone(), n: m.n });
    }
}
