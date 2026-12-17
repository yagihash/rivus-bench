// types: the repository's data: two entities with their key types, the codecs that turn them into text, and the traits of what they sit on.
use std::cell::RefCell;
use std::rc::Rc;

pub type Pred<V> = Box<dyn Fn(&V) -> bool>;
pub type Rewrite<V> = Box<dyn Fn(V) -> V>;
pub type Loader<V> = Box<dyn Fn(&str) -> Option<V>>;

/// Key is a key type: the text of the key.
pub trait Key {
    fn text(&self) -> String;
}

pub struct UserID(pub String);
pub struct OrderID(pub String);

impl Key for UserID {
    fn text(&self) -> String {
        {{probe}}
        self.0.clone()
    }
}

impl Key for OrderID {
    fn text(&self) -> String {
        {{probe}}
        self.0.clone()
    }
}

#[derive(Clone)]
pub struct User {
    pub name: String,
    pub email: String,
}

#[derive(Clone)]
pub struct Order {
    pub item: String,
    pub qty: i64,
}

/// Rec is what a store keeps: a key and the encoded text.
#[derive(Clone)]
pub struct Rec {
    pub key: String,
    pub data: String,
}

pub trait Store {
    fn put(&mut self, key: &str, data: &str);
    fn rows(&self) -> &[Rec];
}

pub trait Codec<V> {
    fn enc(&self, v: &V) -> String;
    fn dec(&self, s: &str) -> V;
}

/// Out is where commits, audit lines and cache keys go: the effects give it the fake writes.
pub trait Out {
    fn publish(&mut self, key: &str, data: &str);
    fn audit(&mut self, line: &str);
    fn cache_key(&mut self, key: &str);
}

pub type Shared = Rc<RefCell<dyn Out>>;

pub struct UserCodec;
pub struct OrderCodec;

impl Codec<User> for UserCodec {
    fn enc(&self, u: &User) -> String {
        {{probe}}
        format!("{}|{}", u.name, u.email)
    }

    fn dec(&self, s: &str) -> User {
        {{probe}}
        let i = s.find('|').unwrap_or(0);
        User { name: s[..i].to_string(), email: s[i + 1..].to_string() }
    }
}

impl Codec<Order> for OrderCodec {
    fn enc(&self, o: &Order) -> String {
        {{probe}}
        format!("{}|{}", o.item, o.qty)
    }

    fn dec(&self, s: &str) -> Order {
        {{probe}}
        let i = s.find('|').unwrap_or(0);
        Order { item: s[..i].to_string(), qty: s[i + 1..].parse().unwrap_or(0) }
    }
}

/// Entry is a line of a Ledger: a note and the tag it is filed under.
#[derive(Clone)]
pub struct Entry {
    pub note: String,
    pub tag: String,
}

/// Ledger is a list of entries behind a trait: add appends one, entries hands the list back as a copy.
pub trait Ledger {
    fn add(&mut self, e: Entry);
    fn entries(&self) -> Vec<Entry>;
}

/// Slot is one element of a Shelf: a mark and the rest.
pub struct Slot {
    pub mark: String,
    pub rest: String,
}

/// A Shelf keeps its slots in a list, and a Desk keeps a Shelf: a mark is three fields deep (desk.shelf.slots[0].mark).
pub struct Shelf {
    pub slots: Vec<Slot>,
}
