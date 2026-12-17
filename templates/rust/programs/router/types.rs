// types: the data of the router: a request, the response that the middleware rewrite on the way up, and the per-request bag.
use std::cell::RefCell;
use std::rc::Rc;

/// Req is a request: the path, a header, the body and an auth token.
pub struct Req {
    pub path: String,
    pub header: String,
    pub body: String,
    pub token: String,
}

/// Resp is what a handler gives back; the middleware change the text on the way up.
pub struct Resp {
    pub status: i64,
    pub text: String,
}

/// Out is where the middleware report: the effects give it the fake writes.
pub trait Out {
    fn log(&mut self, line: &str);
    fn metric(&mut self, n: i64);
    fn err(&mut self, text: &str);
    fn respond(&mut self, r: &Resp);
}

pub type Shared = Rc<RefCell<dyn Out>>;

/// Ctx is the per-request bag: (key, value) slots read by key, created on first use, never iterated.
pub struct Ctx {
    slots: Vec<(String, String)>,
}

impl Ctx {
    pub fn new() -> Ctx {
        {{probe}}
        Ctx { slots: Vec::new() }
    }

    fn at(&mut self, k: &str) -> usize {
        {{probe}}
        for (i, s) in self.slots.iter().enumerate() {
            if s.0 == k {
                return i;
            }
        }
        self.slots.push((k.to_string(), String::new()));
        self.slots.len() - 1
    }

    pub fn set(&mut self, k: &str, v: &str) {
        {{probe}}
        let i = self.at(k);
        {{layer "bset"}}self.slots[i].1 = v.to_string();
    }

    pub fn get(&mut self, k: &str) -> String {
        {{probe}}
        let i = self.at(k);
        {{layer "bget"}}self.slots[i].1.clone()
    }
}

/// A handler answers a request, or fails with the text of the failure; a middleware takes the next handler and gives one.
pub type Handler = Box<dyn Fn(&mut Ctx, &Req) -> Result<Resp, String>>;

/// A middleware wraps the next handler: the chain builds the handler of a request from them.
pub type Middleware = Box<dyn Fn(Handler) -> Handler>;

/// Hold is what a table handler writes.
pub struct Hold {
    pub out: String,
}

/// Named is an element of a handler table: a name and a function value.
pub struct Named {
    pub name: &'static str,
    pub run: Box<dyn Fn(&mut Hold)>,
}
