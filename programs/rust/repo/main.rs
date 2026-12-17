// A repository layer with two instantiations in one unit of work: users and orders, a closure predicate, a cache over the orders, and a
// commit that the unit of work runs when it is dropped.
use crate::effects::{Effects, Table};
use crate::repo::{has_name, lookup, new_book, Desk, redact_email, Cached, Repo, Tx, Uow};
use crate::types::{Entry, Order, OrderCodec, OrderID, Shared, User, UserCodec, UserID};
use std::cell::RefCell;
use std::rc::Rc;

struct World {
    tx: Rc<RefCell<Tx>>,
    users: Repo<UserID, User>,
    orders: Rc<RefCell<Repo<OrderID, Order>>>,
    ocache: Cached<Order>,
}

fn open(tenant: &str) -> World {
    
    let out: Shared = Rc::new(RefCell::new(Effects::new()));
    let tx = Rc::new(RefCell::new(Tx::new(&out)));
    let users = Repo::<UserID, User>::new(Box::new(Table::new()), Box::new(UserCodec), &tx, &out, tenant);
    let orders = Rc::new(RefCell::new(Repo::<OrderID, Order>::new(Box::new(Table::new()), Box::new(OrderCodec), &tx, &out, tenant)));
    let ocache = Cached::new(lookup(&orders), &out);
    World { tx, users, orders, ocache }
}

/// in_tx runs the body in a unit of work; the Uow is dropped before the world, so the commit sees the repositories.
fn in_tx(tenant: &str, body: impl FnOnce(&mut World)) {
    
    let mut w = open(tenant);
    let _u = Uow::new(&w.tx);
    body(&mut w);
}

fn tenant() -> String {
    
    source_string_at("s-tenant")
}

fn user() -> User {
    
    User { name: source_string_at("s-name"), email: source_string_at("s-email") }
}

/// repo_users creates a user, overwrites its email, and copies the users with a name.
pub fn repo_users() {
    
    in_tx(&tenant(), |w: &mut World| {
        
        w.users.create(&UserID(String::from("u1")), &user());
        w.users.update(&UserID(String::from("u1")), &redact_email());
        let found = w.users.find(&has_name());
        for u in &found {
            w.users.create(&UserID(String::from("copy")), u);
        }
    });
}

/// repo_orders creates an order and a user, and reads the order twice through the cache, the second time from it.
pub fn repo_orders() {
    
    in_tx(&tenant(), |w: &mut World| {
        
        let t = w.orders.borrow().tenant.clone();
        w.orders.borrow_mut().create(&OrderID(String::from("o1")), &Order { item: source_string_at("s-item"), qty: source_at("s-qty") });
        w.users.create(&UserID(String::from("u1")), &user());
        w.ocache.get(&t, "o1");
        if let Some(o) = w.ocache.get(&t, "o1") {
            w.orders.borrow_mut().create(&OrderID(String::from("o2")), &o);
        }
    });
}

/// repo_miss looks up a key that nobody stored, so the found branch is dead.
pub fn repo_miss() {
    
    in_tx(&tenant(), |w: &mut World| {
        
        let k = source_string_at("s-key");
        let t = w.orders.borrow().tenant.clone();
        if let Some(o) = w.ocache.get(&t, &k) {
            w.users.create(&UserID(String::from("hit")), &User { name: k.clone(), email: o.item });
        }
    });
}

/// repo_ledger adds an entry to a Ledger and reads the copy it hands back.
pub fn repo_ledger() {
    
    let mut lg = new_book();
    lg.add(Entry { note: source_string_at("s-lnote"), tag: source_string_at("s-ltag") });
    let got = lg.entries();
    let first = &got[0];
    sink_string_at("k-lnote", first.note.clone());
    sink_string_at("k-ltag", first.tag.clone());
}

/// repo_desk stamps the mark of the first slot of a desk's shelf and reads the mark and the rest back.
pub fn repo_desk() {
    
    let mut dk = Desk::new();
    dk.stamp(source_string_at("s-dmark"));
    sink_string_at("k-dmark", dk.mark());
    sink_string_at("k-drest", dk.rest());
}
