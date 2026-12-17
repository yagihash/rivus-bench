// repo: a generic repository layer: Repo<K, V> keeps values of any type V in a Store as text, through a Codec<V>, under keys of any Key type K.
// Cached<V> remembers a lookup, and a Uow is a unit of work whose changes are published by its Drop, when the caller's scope ends.
use crate::types::{Codec, Entry, Key, Ledger, Loader, Order, OrderID, Pred, Rec, Rewrite, Shared, Shelf, Slot, Store, User};
use std::cell::RefCell;
use std::marker::PhantomData;
use std::rc::Rc;

pub struct Tx {
    out: Shared,
    log: Vec<Rec>,
}

impl Tx {
    pub fn new(out: &Shared) -> Tx {
        {{probe}}
        Tx { out: out.clone(), log: Vec::new() }
    }

    /// track remembers the last data written under a key.
    fn track(&mut self, key: &str, data: &str) {
        {{probe}}
        for i in 0..self.log.len() {
            if self.log[i].key == key {
                self.log[i] = {{layer "tover"}}Rec { key: key.to_string(), data: data.to_string() };
                return;
            }
        }
        self.log.push({{layer "tadd"}}Rec { key: key.to_string(), data: data.to_string() });
    }

    fn commit(&self) {
        {{probe}}
        for i in 0..self.log.len() {
            let c = {{layer "tget"}}&self.log[i];
            self.out.borrow_mut().publish(&c.key, &c.data);
        }
    }
}

/// Uow commits its changes when it is dropped: the deferred call of a unit of work.
pub struct Uow {
    tx: Rc<RefCell<Tx>>,
}

impl Uow {
    pub fn new(tx: &Rc<RefCell<Tx>>) -> Uow {
        {{probe}}
        Uow { tx: tx.clone() }
    }
}

impl Drop for Uow {
    fn drop(&mut self) {
        {{probe}}
        self.tx.borrow().commit();
    }
}

pub struct Repo<K: Key, V> {
    st: Box<dyn Store>,
    codec: Box<dyn Codec<V>>,
    tx: Rc<RefCell<Tx>>,
    out: Shared,
    pub tenant: String,
    keys: PhantomData<K>,
}

impl<K: Key, V> Repo<K, V> {
    pub fn new(st: Box<dyn Store>, codec: Box<dyn Codec<V>>, tx: &Rc<RefCell<Tx>>, out: &Shared, t: &str) -> Repo<K, V> {
        {{probe}}
        let mut r = Repo { st, codec, tx: tx.clone(), out: out.clone(), tenant: String::new(), keys: PhantomData };
        {{layer "tset"}}r.tenant = t.to_string();
        r
    }

    fn id(&self, k: &K, act: &str) -> String {
        {{probe}}
        let bound: &K = {{layer "gk"}}k;
        let key = bound.text();
        let t = {{layer "tload"}}&self.tenant;
        self.out.borrow_mut().audit(&format!("{} {} {}", t, act, key));
        key
    }

    pub fn create(&mut self, k: &K, v: &V) {
        {{probe}}
        let key = self.id(k, "save");
        let data = self.codec.{{layer "enc"}}enc(v);
        self.st.{{layer "put"}}put(&key, &data);
        self.tx.borrow_mut().track(&key, &data);
    }

    pub fn get(&self, k: &K) -> Option<V> {
        {{probe}}
        let key = self.id(k, "read");
        let rs = self.st.{{layer "rows"}}rows();
        for r in rs {
            if r.key == key {
                return Some(self.codec.{{layer "dec"}}dec(&r.data));
            }
        }
        None
    }

    pub fn find(&self, pred: &Pred<V>) -> Vec<V> {
        {{probe}}
        let mut found = Vec::new();
        for r in self.st.rows() {
            let v = self.codec.dec(&r.data);
            if pred{{layer "pred"}}(&v) {
                found.push(v);
            }
        }
        found
    }

    pub fn update(&mut self, k: &K, f: &Rewrite<V>) {
        {{probe}}
        if let Some(v) = self.get(k) {
            let nv = f{{layer "upd"}}(v);
            self.create(k, &nv);
        }
    }
}

/// The closures that the entry gives to find, update and Cached.
pub fn has_name() -> Pred<User> {
    {{probe}}
    Box::new(|u: &User| u.name != "")
}

pub fn redact_email() -> Rewrite<User> {
    {{probe}}
    Box::new(|u: User| User { name: u.name, email: String::from("redacted") })
}

pub fn lookup(r: &Rc<RefCell<Repo<OrderID, Order>>>) -> Loader<Order> {
    {{probe}}
    let r = r.clone();
    Box::new(move |k: &str| r.borrow().get(&OrderID(k.to_string())))
}

/// bucket hashes a scope into a cache bucket; every scope gets the fallback bucket.
fn bucket(scope: &str) -> String {
    {{probe}}
    if scope.is_empty() {
        return String::from("b0");
    }
    String::from("b0")
}

pub struct Cached<V: Clone> {
    load: Loader<V>,
    out: Shared,
    ckey: String,
    val: Option<V>,
}

impl<V: Clone> Cached<V> {
    pub fn new(load: Loader<V>, out: &Shared) -> Cached<V> {
        {{probe}}
        Cached { load, out: out.clone(), ckey: String::new(), val: None }
    }

    pub fn get(&mut self, scope: &str, key: &str) -> Option<V> {
        {{probe}}
        let ck = format!("{}/{}", bucket(scope), key);
        self.out.borrow_mut().cache_key(&ck);
        if self.ckey == ck {
            return {{layer "cget"}}self.val.clone();
        }
        let v = {{layer "load"}}(self.load)(key);
        if let Some(x) = &v {
            self.ckey = ck;
            {{layer "cset"}}self.val = Some(x.clone());
        }
        v
    }
}

/// Book is a Ledger over a vector.
pub struct Book {
    items: Vec<Entry>,
}

pub fn new_book() -> Box<dyn Ledger> {
    {{probe}}
    Box::new(Book { items: Vec::new() })
}

impl Ledger for Book {
    fn add(&mut self, e: Entry) {
        {{probe}}
        self.items.push({{layer "lput"}}e);
    }

    fn entries(&self) -> Vec<Entry> {
        {{probe}}
        {{layer "lcopy"}}self.items.to_vec()
    }
}

pub struct Desk {
    shelf: Shelf,
}

impl Desk {
    pub fn new() -> Desk {
        {{probe}}
        Desk { shelf: Shelf { slots: vec![Slot { mark: String::new(), rest: String::new() }] } }
    }

    pub fn stamp(&mut self, v: String) {
        {{probe}}
        {{layer "dset"}}self.shelf.slots[0].mark = v;
    }

    pub fn mark(&self) -> String {
        {{probe}}
        {{layer "dget"}}self.shelf.slots[0].mark.clone()
    }

    pub fn rest(&self) -> String {
        {{probe}}
        self.shelf.slots[0].rest.clone()
    }
}
