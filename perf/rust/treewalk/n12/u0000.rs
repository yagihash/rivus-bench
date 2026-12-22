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
        *self.left.borrow_mut() = Some(parts[3].clone());
        *self.right.borrow_mut() = Some(parts[4].clone());
        *self.parent.borrow_mut() = Some(Rc::downgrade(&parts[0]));
    }
}

#[derive(Default)]
pub struct K2 {
    pub left: RefCell<Option<Rc<dyn Part>>>,
    pub right: RefCell<Option<Rc<dyn Part>>>,
    pub parent: RefCell<Option<Weak<dyn Part>>>,
    pub done: Cell<bool>,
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
        let mut r = x + source(1);
        sink(2, r);
        self.each(&mut |ch| r = ch.walk(r));
        r
    }
}

impl K2 {
    pub fn link(&self, parts: &[Rc<dyn Part>]) {
        *self.left.borrow_mut() = Some(parts[5].clone());
        *self.right.borrow_mut() = Some(parts[6].clone());
        *self.parent.borrow_mut() = Some(Rc::downgrade(&parts[0]));
    }
}

#[derive(Default)]
pub struct K3 {
    pub left: RefCell<Option<Rc<dyn Part>>>,
    pub right: RefCell<Option<Rc<dyn Part>>>,
    pub parent: RefCell<Option<Weak<dyn Part>>>,
    pub done: Cell<bool>,
}

impl Part for K3 {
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
        let mut r = x + 13;
        sink(3, r);
        self.each(&mut |ch| r = ch.walk(r));
        r
    }
}

impl K3 {
    pub fn link(&self, parts: &[Rc<dyn Part>]) {
        *self.left.borrow_mut() = Some(parts[7].clone());
        *self.right.borrow_mut() = Some(parts[8].clone());
        *self.parent.borrow_mut() = Some(Rc::downgrade(&parts[1]));
    }
}

#[derive(Default)]
pub struct K4 {
    pub left: RefCell<Option<Rc<dyn Part>>>,
    pub right: RefCell<Option<Rc<dyn Part>>>,
    pub parent: RefCell<Option<Weak<dyn Part>>>,
    pub done: Cell<bool>,
}

impl Part for K4 {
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
        let mut r = x + source(2);
        sink(4, r);
        self.each(&mut |ch| r = ch.walk(r));
        r
    }
}

impl K4 {
    pub fn link(&self, parts: &[Rc<dyn Part>]) {
        *self.left.borrow_mut() = Some(parts[9].clone());
        *self.right.borrow_mut() = Some(parts[10].clone());
        *self.parent.borrow_mut() = Some(Rc::downgrade(&parts[1]));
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
        *self.left.borrow_mut() = Some(parts[3].clone());
        *self.right.borrow_mut() = Some(parts[4].clone());
        *self.parent.borrow_mut() = Some(Rc::downgrade(&parts[0]));
    }
}

#[derive(Default)]
pub struct S_K2 {
    pub left: RefCell<Option<Rc<dyn S_Part>>>,
    pub right: RefCell<Option<Rc<dyn S_Part>>>,
    pub parent: RefCell<Option<Weak<dyn S_Part>>>,
    pub done: Cell<bool>,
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
        let mut r = x + &source_string(1);
        sink_string(2, &r);
        self.each(&mut |ch| r = ch.walk(r.clone()));
        r
    }
}

impl S_K2 {
    pub fn link(&self, parts: &[Rc<dyn S_Part>]) {
        *self.left.borrow_mut() = Some(parts[5].clone());
        *self.right.borrow_mut() = Some(parts[6].clone());
        *self.parent.borrow_mut() = Some(Rc::downgrade(&parts[0]));
    }
}

#[derive(Default)]
pub struct S_K3 {
    pub left: RefCell<Option<Rc<dyn S_Part>>>,
    pub right: RefCell<Option<Rc<dyn S_Part>>>,
    pub parent: RefCell<Option<Weak<dyn S_Part>>>,
    pub done: Cell<bool>,
}

impl S_Part for S_K3 {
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
        let mut r = format!("{}{}", x, 13);
        sink_string(3, &r);
        self.each(&mut |ch| r = ch.walk(r.clone()));
        r
    }
}

impl S_K3 {
    pub fn link(&self, parts: &[Rc<dyn S_Part>]) {
        *self.left.borrow_mut() = Some(parts[7].clone());
        *self.right.borrow_mut() = Some(parts[8].clone());
        *self.parent.borrow_mut() = Some(Rc::downgrade(&parts[1]));
    }
}

#[derive(Default)]
pub struct S_K4 {
    pub left: RefCell<Option<Rc<dyn S_Part>>>,
    pub right: RefCell<Option<Rc<dyn S_Part>>>,
    pub parent: RefCell<Option<Weak<dyn S_Part>>>,
    pub done: Cell<bool>,
}

impl S_Part for S_K4 {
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
        let mut r = x + &source_string(2);
        sink_string(4, &r);
        self.each(&mut |ch| r = ch.walk(r.clone()));
        r
    }
}

impl S_K4 {
    pub fn link(&self, parts: &[Rc<dyn S_Part>]) {
        *self.left.borrow_mut() = Some(parts[9].clone());
        *self.right.borrow_mut() = Some(parts[10].clone());
        *self.parent.borrow_mut() = Some(Rc::downgrade(&parts[1]));
    }
}
