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
