use std::cell::{Cell, RefCell};
use std::rc::{Rc, Weak};

pub trait Follower {
    fn refresh(&self);
}

pub trait Observable {
    fn item(&self) -> &Item;

    fn value(&self) -> i64;

    fn set(&self, next: i64) {
        if next == self.value() {
            return;
        }
        self.item().held.set(next);
        let followers = self.item().followers.borrow().clone();
        for follower in followers {
            if let Some(follower) = follower.upgrade() {
                follower.refresh();
            }
        }
    }
}

pub struct Item {
    pub held: Cell<i64>,
    pub followers: RefCell<Vec<Weak<dyn Follower>>>,
}

impl Item {
    pub fn new(held: i64) -> Item {
        Item { held: Cell::new(held), followers: RefCell::new(Vec::new()) }
    }

    pub fn follow<F: Follower + 'static>(&self, next: &Rc<F>) {
        let next = Rc::downgrade(next);
        self.followers.borrow_mut().push(next);
    }
}

impl Observable for Item {
    fn item(&self) -> &Item {
        self
    }

    fn value(&self) -> i64 {
        self.held.get()
    }
}

pub struct Watch {
    from: Rc<dyn Observable>,
    show: Box<dyn Fn(i64)>,
    last: Item,
}

impl Watch {
    pub fn new(from: Rc<dyn Observable>, show: Box<dyn Fn(i64)>) -> Watch {
        let last = Item::new(from.value());
        Watch { from, show, last }
    }
}

impl Follower for Watch {
    fn refresh(&self) {
        let now = self.from.value();
        if now == self.last.value() {
            return;
        }
        self.last.set(now);
        (self.show)(now);
    }
}

pub trait S_Follower {
    fn refresh(&self);
}

pub trait S_Observable {
    fn item(&self) -> &S_Item;

    fn value(&self) -> String;

    fn set(&self, next: String) {
        if next == self.value() {
            return;
        }
        *self.item().held.borrow_mut() = next;
        let followers = self.item().followers.borrow().clone();
        for follower in followers {
            if let Some(follower) = follower.upgrade() {
                follower.refresh();
            }
        }
    }
}

pub struct S_Item {
    pub held: RefCell<String>,
    pub followers: RefCell<Vec<Weak<dyn S_Follower>>>,
}

impl S_Item {
    pub fn new(held: String) -> S_Item {
        S_Item { held: RefCell::new(held), followers: RefCell::new(Vec::new()) }
    }

    pub fn follow<F: S_Follower + 'static>(&self, next: &Rc<F>) {
        let next = Rc::downgrade(next);
        self.followers.borrow_mut().push(next);
    }
}

impl S_Observable for S_Item {
    fn item(&self) -> &S_Item {
        self
    }

    fn value(&self) -> String {
        self.held.borrow().clone()
    }
}

pub struct S_Watch {
    from: Rc<dyn S_Observable>,
    show: Box<dyn Fn(String)>,
    last: S_Item,
}

impl S_Watch {
    pub fn new(from: Rc<dyn S_Observable>, show: Box<dyn Fn(String)>) -> S_Watch {
        let last = S_Item::new(from.value());
        S_Watch { from, show, last }
    }
}

impl S_Follower for S_Watch {
    fn refresh(&self) {
        let now = self.from.value();
        if now == self.last.value() {
            return;
        }
        self.last.set(now.clone());
        (self.show)(now);
    }
}
