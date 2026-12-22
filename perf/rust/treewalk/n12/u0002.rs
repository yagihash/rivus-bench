use std::cell::{Cell, RefCell};
use std::rc::{Rc, Weak};
use crate::bench::{sink, source, sink_string, source_string};
use crate::u0000::{Part, S_Part};

#[derive(Default)]
pub struct K10 {
    pub left: RefCell<Option<Rc<dyn Part>>>,
    pub right: RefCell<Option<Rc<dyn Part>>>,
    pub parent: RefCell<Option<Weak<dyn Part>>>,
    pub done: Cell<bool>,
}

impl Part for K10 {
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
        let mut r = x + source(6);
        sink(10, r);
        self.each(&mut |ch| r = ch.walk(r));
        r
    }
}

impl K10 {
    pub fn link(&self, parts: &[Rc<dyn Part>]) {
        *self.parent.borrow_mut() = Some(Rc::downgrade(&parts[4]));
    }
}

#[derive(Default)]
pub struct K11 {
    pub left: RefCell<Option<Rc<dyn Part>>>,
    pub right: RefCell<Option<Rc<dyn Part>>>,
    pub parent: RefCell<Option<Weak<dyn Part>>>,
    pub done: Cell<bool>,
    pub spare: RefCell<i64>,
    pub own: i64,
}

impl Part for K11 {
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
        self.spare.replace(source(7));
        let mut r = x + 21;
        sink(11, self.own);
        self.each(&mut |ch| r = ch.walk(r));
        r
    }
}

impl K11 {
    pub fn link(&self, parts: &[Rc<dyn Part>]) {
        *self.parent.borrow_mut() = Some(Rc::downgrade(&parts[5]));
    }
}

#[derive(Default)]
pub struct S_K10 {
    pub left: RefCell<Option<Rc<dyn S_Part>>>,
    pub right: RefCell<Option<Rc<dyn S_Part>>>,
    pub parent: RefCell<Option<Weak<dyn S_Part>>>,
    pub done: Cell<bool>,
}

impl S_Part for S_K10 {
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
        let mut r = x + &source_string(6);
        sink_string(10, &r);
        self.each(&mut |ch| r = ch.walk(r.clone()));
        r
    }
}

impl S_K10 {
    pub fn link(&self, parts: &[Rc<dyn S_Part>]) {
        *self.parent.borrow_mut() = Some(Rc::downgrade(&parts[4]));
    }
}

#[derive(Default)]
pub struct S_K11 {
    pub left: RefCell<Option<Rc<dyn S_Part>>>,
    pub right: RefCell<Option<Rc<dyn S_Part>>>,
    pub parent: RefCell<Option<Weak<dyn S_Part>>>,
    pub done: Cell<bool>,
    pub spare: RefCell<String>,
    pub own: String,
}

impl S_Part for S_K11 {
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
        self.spare.replace(source_string(7));
        let mut r = format!("{}{}", x, 21);
        sink_string(11, &self.own);
        self.each(&mut |ch| r = ch.walk(r.clone()));
        r
    }
}

impl S_K11 {
    pub fn link(&self, parts: &[Rc<dyn S_Part>]) {
        *self.parent.borrow_mut() = Some(Rc::downgrade(&parts[5]));
    }
}
