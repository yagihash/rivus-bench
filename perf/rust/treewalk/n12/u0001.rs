use std::cell::{Cell, RefCell};
use std::rc::{Rc, Weak};
use crate::bench::{sink, source, sink_string, source_string};
use crate::u0000::{Part, S_Part};

#[derive(Default)]
pub struct K5 {
    pub left: RefCell<Option<Rc<dyn Part>>>,
    pub right: RefCell<Option<Rc<dyn Part>>>,
    pub parent: RefCell<Option<Weak<dyn Part>>>,
    pub done: Cell<bool>,
}

impl Part for K5 {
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
        let mut r = x + 15;
        sink(5, r);
        self.each(&mut |ch| r = ch.walk(r));
        r
    }
}

impl K5 {
    pub fn link(&self, parts: &[Rc<dyn Part>]) {
        *self.left.borrow_mut() = Some(parts[11].clone());
        *self.parent.borrow_mut() = Some(Rc::downgrade(&parts[2]));
    }
}

#[derive(Default)]
pub struct K6 {
    pub left: RefCell<Option<Rc<dyn Part>>>,
    pub right: RefCell<Option<Rc<dyn Part>>>,
    pub parent: RefCell<Option<Weak<dyn Part>>>,
    pub done: Cell<bool>,
}

impl Part for K6 {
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
        let mut r = x + source(3);
        sink(6, r);
        self.each(&mut |ch| r = ch.walk(r));
        r
    }
}

impl K6 {
    pub fn link(&self, parts: &[Rc<dyn Part>]) {
        *self.parent.borrow_mut() = Some(Rc::downgrade(&parts[2]));
    }
}

#[derive(Default)]
pub struct K7 {
    pub left: RefCell<Option<Rc<dyn Part>>>,
    pub right: RefCell<Option<Rc<dyn Part>>>,
    pub parent: RefCell<Option<Weak<dyn Part>>>,
    pub done: Cell<bool>,
}

impl Part for K7 {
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
        let mut r = x + 17;
        sink(7, r);
        self.each(&mut |ch| r = ch.walk(r));
        r
    }
}

impl K7 {
    pub fn link(&self, parts: &[Rc<dyn Part>]) {
        *self.parent.borrow_mut() = Some(Rc::downgrade(&parts[3]));
    }
}

#[derive(Default)]
pub struct K8 {
    pub left: RefCell<Option<Rc<dyn Part>>>,
    pub right: RefCell<Option<Rc<dyn Part>>>,
    pub parent: RefCell<Option<Weak<dyn Part>>>,
    pub done: Cell<bool>,
}

impl Part for K8 {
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
        let mut r = x + source(4);
        sink(8, r);
        self.each(&mut |ch| r = ch.walk(r));
        r
    }
}

impl K8 {
    pub fn link(&self, parts: &[Rc<dyn Part>]) {
        *self.parent.borrow_mut() = Some(Rc::downgrade(&parts[3]));
    }
}

#[derive(Default)]
pub struct K9 {
    pub left: RefCell<Option<Rc<dyn Part>>>,
    pub right: RefCell<Option<Rc<dyn Part>>>,
    pub parent: RefCell<Option<Weak<dyn Part>>>,
    pub done: Cell<bool>,
    pub spare: RefCell<i64>,
    pub own: i64,
}

impl Part for K9 {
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
        self.spare.replace(source(5));
        let mut r = x + 19;
        sink(9, self.own);
        self.each(&mut |ch| r = ch.walk(r));
        r
    }
}

impl K9 {
    pub fn link(&self, parts: &[Rc<dyn Part>]) {
        *self.parent.borrow_mut() = Some(Rc::downgrade(&parts[4]));
    }
}

#[derive(Default)]
pub struct S_K5 {
    pub left: RefCell<Option<Rc<dyn S_Part>>>,
    pub right: RefCell<Option<Rc<dyn S_Part>>>,
    pub parent: RefCell<Option<Weak<dyn S_Part>>>,
    pub done: Cell<bool>,
}

impl S_Part for S_K5 {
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
        let mut r = format!("{}{}", x, 15);
        sink_string(5, &r);
        self.each(&mut |ch| r = ch.walk(r.clone()));
        r
    }
}

impl S_K5 {
    pub fn link(&self, parts: &[Rc<dyn S_Part>]) {
        *self.left.borrow_mut() = Some(parts[11].clone());
        *self.parent.borrow_mut() = Some(Rc::downgrade(&parts[2]));
    }
}

#[derive(Default)]
pub struct S_K6 {
    pub left: RefCell<Option<Rc<dyn S_Part>>>,
    pub right: RefCell<Option<Rc<dyn S_Part>>>,
    pub parent: RefCell<Option<Weak<dyn S_Part>>>,
    pub done: Cell<bool>,
}

impl S_Part for S_K6 {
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
        let mut r = x + &source_string(3);
        sink_string(6, &r);
        self.each(&mut |ch| r = ch.walk(r.clone()));
        r
    }
}

impl S_K6 {
    pub fn link(&self, parts: &[Rc<dyn S_Part>]) {
        *self.parent.borrow_mut() = Some(Rc::downgrade(&parts[2]));
    }
}

#[derive(Default)]
pub struct S_K7 {
    pub left: RefCell<Option<Rc<dyn S_Part>>>,
    pub right: RefCell<Option<Rc<dyn S_Part>>>,
    pub parent: RefCell<Option<Weak<dyn S_Part>>>,
    pub done: Cell<bool>,
}

impl S_Part for S_K7 {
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
        let mut r = format!("{}{}", x, 17);
        sink_string(7, &r);
        self.each(&mut |ch| r = ch.walk(r.clone()));
        r
    }
}

impl S_K7 {
    pub fn link(&self, parts: &[Rc<dyn S_Part>]) {
        *self.parent.borrow_mut() = Some(Rc::downgrade(&parts[3]));
    }
}

#[derive(Default)]
pub struct S_K8 {
    pub left: RefCell<Option<Rc<dyn S_Part>>>,
    pub right: RefCell<Option<Rc<dyn S_Part>>>,
    pub parent: RefCell<Option<Weak<dyn S_Part>>>,
    pub done: Cell<bool>,
}

impl S_Part for S_K8 {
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
        let mut r = x + &source_string(4);
        sink_string(8, &r);
        self.each(&mut |ch| r = ch.walk(r.clone()));
        r
    }
}

impl S_K8 {
    pub fn link(&self, parts: &[Rc<dyn S_Part>]) {
        *self.parent.borrow_mut() = Some(Rc::downgrade(&parts[3]));
    }
}

#[derive(Default)]
pub struct S_K9 {
    pub left: RefCell<Option<Rc<dyn S_Part>>>,
    pub right: RefCell<Option<Rc<dyn S_Part>>>,
    pub parent: RefCell<Option<Weak<dyn S_Part>>>,
    pub done: Cell<bool>,
    pub spare: RefCell<String>,
    pub own: String,
}

impl S_Part for S_K9 {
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
        self.spare.replace(source_string(5));
        let mut r = format!("{}{}", x, 19);
        sink_string(9, &self.own);
        self.each(&mut |ch| r = ch.walk(r.clone()));
        r
    }
}

impl S_K9 {
    pub fn link(&self, parts: &[Rc<dyn S_Part>]) {
        *self.parent.borrow_mut() = Some(Rc::downgrade(&parts[4]));
    }
}
