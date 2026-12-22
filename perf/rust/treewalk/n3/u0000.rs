use std::cell::{Cell, RefCell};
use std::rc::{Rc, Weak};
use crate::bench::{sink, source, sink_string, source_string};

pub trait Part {
    fn each(&self, f: &mut dyn FnMut(&dyn Part));
    fn walk(&self, x: i64) -> i64;
}

#[derive(Default)]
pub struct K0 {
    pub left: RefCell<Option<Rc<dyn Part>>>,
    pub right: RefCell<Option<Rc<dyn Part>>>,
    pub parent: RefCell<Option<Weak<dyn Part>>>,
    pub done: Cell<bool>,
}

impl Part for K0 {
    fn each(&self, f: &mut dyn FnMut(&dyn Part)) {
        if let Some(c) = self.left.borrow().as_ref() {
            f(c.as_ref());
        }
        if let Some(c) = self.right.borrow().as_ref() {
            f(c.as_ref());
        }
        if let Some(c) = self.parent.borrow().as_ref().and_then(Weak::upgrade) {
            f(c.as_ref());
        }
    }

    fn walk(&self, x: i64) -> i64 {
        if self.done.get() {
            return x;
        }
        self.done.set(true);
        let mut r = x + source(0);
        sink(0, r);
        self.each(&mut |ch| r = ch.walk(r));
        r
    }
}

impl K0 {
    pub fn link(&self, parts: &[Rc<dyn Part>]) {
        *self.left.borrow_mut() = Some(parts[1].clone());
        *self.right.borrow_mut() = Some(parts[2].clone());
    }
}

#[derive(Default)]
pub struct K1 {
    pub left: RefCell<Option<Rc<dyn Part>>>,
    pub right: RefCell<Option<Rc<dyn Part>>>,
    pub parent: RefCell<Option<Weak<dyn Part>>>,
    pub done: Cell<bool>,
}

impl Part for K1 {
    fn each(&self, f: &mut dyn FnMut(&dyn Part)) {
        if let Some(c) = self.left.borrow().as_ref() {
            f(c.as_ref());
        }
        if let Some(c) = self.right.borrow().as_ref() {
            f(c.as_ref());
        }
        if let Some(c) = self.parent.borrow().as_ref().and_then(Weak::upgrade) {
            f(c.as_ref());
        }
    }

    fn walk(&self, x: i64) -> i64 {
        if self.done.get() {
            return x;
        }
        self.done.set(true);
        let mut r = x + 11;
        sink(1, r);
        self.each(&mut |ch| r = ch.walk(r));
        r
    }
}

impl K1 {
    pub fn link(&self, parts: &[Rc<dyn Part>]) {
        *self.parent.borrow_mut() = Some(Rc::downgrade(&parts[0]));
    }
}

#[derive(Default)]
pub struct K2 {
    pub left: RefCell<Option<Rc<dyn Part>>>,
    pub right: RefCell<Option<Rc<dyn Part>>>,
    pub parent: RefCell<Option<Weak<dyn Part>>>,
    pub done: Cell<bool>,
    pub spare: RefCell<i64>,
    pub own: i64,
}

impl Part for K2 {
    fn each(&self, f: &mut dyn FnMut(&dyn Part)) {
        if let Some(c) = self.left.borrow().as_ref() {
            f(c.as_ref());
        }
        if let Some(c) = self.right.borrow().as_ref() {
            f(c.as_ref());
        }
        if let Some(c) = self.parent.borrow().as_ref().and_then(Weak::upgrade) {
            f(c.as_ref());
        }
    }

    fn walk(&self, x: i64) -> i64 {
        if self.done.get() {
            return x;
        }
        self.done.set(true);
        self.spare.replace(source(1));
        let mut r = x + 12;
        sink(2, self.own);
        self.each(&mut |ch| r = ch.walk(r));
        r
    }
}

impl K2 {
    pub fn link(&self, parts: &[Rc<dyn Part>]) {
        *self.parent.borrow_mut() = Some(Rc::downgrade(&parts[0]));
    }
}

pub trait S_Part {
    fn each(&self, f: &mut dyn FnMut(&dyn S_Part));
    fn walk(&self, x: String) -> String;
}

#[derive(Default)]
pub struct S_K0 {
    pub left: RefCell<Option<Rc<dyn S_Part>>>,
    pub right: RefCell<Option<Rc<dyn S_Part>>>,
    pub parent: RefCell<Option<Weak<dyn S_Part>>>,
    pub done: Cell<bool>,
}

impl S_Part for S_K0 {
    fn each(&self, f: &mut dyn FnMut(&dyn S_Part)) {
        if let Some(c) = self.left.borrow().as_ref() {
            f(c.as_ref());
        }
        if let Some(c) = self.right.borrow().as_ref() {
            f(c.as_ref());
        }
        if let Some(c) = self.parent.borrow().as_ref().and_then(Weak::upgrade) {
            f(c.as_ref());
        }
    }

    fn walk(&self, x: String) -> String {
        if self.done.get() {
            return x;
        }
        self.done.set(true);
        let mut r = x + &source_string(0);
        sink_string(0, &r);
        self.each(&mut |ch| r = ch.walk(r.clone()));
        r
    }
}

impl S_K0 {
    pub fn link(&self, parts: &[Rc<dyn S_Part>]) {
        *self.left.borrow_mut() = Some(parts[1].clone());
        *self.right.borrow_mut() = Some(parts[2].clone());
    }
}

#[derive(Default)]
pub struct S_K1 {
    pub left: RefCell<Option<Rc<dyn S_Part>>>,
    pub right: RefCell<Option<Rc<dyn S_Part>>>,
    pub parent: RefCell<Option<Weak<dyn S_Part>>>,
    pub done: Cell<bool>,
}

impl S_Part for S_K1 {
    fn each(&self, f: &mut dyn FnMut(&dyn S_Part)) {
        if let Some(c) = self.left.borrow().as_ref() {
            f(c.as_ref());
        }
        if let Some(c) = self.right.borrow().as_ref() {
            f(c.as_ref());
        }
        if let Some(c) = self.parent.borrow().as_ref().and_then(Weak::upgrade) {
            f(c.as_ref());
        }
    }

    fn walk(&self, x: String) -> String {
        if self.done.get() {
            return x;
        }
        self.done.set(true);
        let mut r = format!("{}{}", x, 11);
        sink_string(1, &r);
        self.each(&mut |ch| r = ch.walk(r.clone()));
        r
    }
}

impl S_K1 {
    pub fn link(&self, parts: &[Rc<dyn S_Part>]) {
        *self.parent.borrow_mut() = Some(Rc::downgrade(&parts[0]));
    }
}

#[derive(Default)]
pub struct S_K2 {
    pub left: RefCell<Option<Rc<dyn S_Part>>>,
    pub right: RefCell<Option<Rc<dyn S_Part>>>,
    pub parent: RefCell<Option<Weak<dyn S_Part>>>,
    pub done: Cell<bool>,
    pub spare: RefCell<String>,
    pub own: String,
}

impl S_Part for S_K2 {
    fn each(&self, f: &mut dyn FnMut(&dyn S_Part)) {
        if let Some(c) = self.left.borrow().as_ref() {
            f(c.as_ref());
        }
        if let Some(c) = self.right.borrow().as_ref() {
            f(c.as_ref());
        }
        if let Some(c) = self.parent.borrow().as_ref().and_then(Weak::upgrade) {
            f(c.as_ref());
        }
    }

    fn walk(&self, x: String) -> String {
        if self.done.get() {
            return x;
        }
        self.done.set(true);
        self.spare.replace(source_string(1));
        let mut r = format!("{}{}", x, 12);
        sink_string(2, &self.own);
        self.each(&mut |ch| r = ch.walk(r.clone()));
        r
    }
}

impl S_K2 {
    pub fn link(&self, parts: &[Rc<dyn S_Part>]) {
        *self.parent.borrow_mut() = Some(Rc::downgrade(&parts[0]));
    }
}
