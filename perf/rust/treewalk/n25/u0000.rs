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
        *self.right.borrow_mut() = Some(parts[12].clone());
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
        *self.left.borrow_mut() = Some(parts[13].clone());
        *self.right.borrow_mut() = Some(parts[14].clone());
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
        *self.left.borrow_mut() = Some(parts[15].clone());
        *self.right.borrow_mut() = Some(parts[16].clone());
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
        *self.left.borrow_mut() = Some(parts[17].clone());
        *self.right.borrow_mut() = Some(parts[18].clone());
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
        *self.left.borrow_mut() = Some(parts[19].clone());
        *self.right.borrow_mut() = Some(parts[20].clone());
        *self.parent.borrow_mut() = Some(Rc::downgrade(&parts[4]));
    }
}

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
        *self.left.borrow_mut() = Some(parts[21].clone());
        *self.right.borrow_mut() = Some(parts[22].clone());
        *self.parent.borrow_mut() = Some(Rc::downgrade(&parts[4]));
    }
}

#[derive(Default)]
pub struct K11 {
    pub left: RefCell<Option<Rc<dyn Part>>>,
    pub right: RefCell<Option<Rc<dyn Part>>>,
    pub parent: RefCell<Option<Weak<dyn Part>>>,
    pub done: Cell<bool>,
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
        let mut r = x + 21;
        sink(11, r);
        self.each(&mut |ch| r = ch.walk(r));
        r
    }
}

impl K11 {
    pub fn link(&self, parts: &[Rc<dyn Part>]) {
        *self.left.borrow_mut() = Some(parts[23].clone());
        *self.right.borrow_mut() = Some(parts[24].clone());
        *self.parent.borrow_mut() = Some(Rc::downgrade(&parts[5]));
    }
}

#[derive(Default)]
pub struct K12 {
    pub left: RefCell<Option<Rc<dyn Part>>>,
    pub right: RefCell<Option<Rc<dyn Part>>>,
    pub parent: RefCell<Option<Weak<dyn Part>>>,
    pub done: Cell<bool>,
}

impl Part for K12 {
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
        let mut r = x + source(7);
        sink(12, r);
        self.each(&mut |ch| r = ch.walk(r));
        r
    }
}

impl K12 {
    pub fn link(&self, parts: &[Rc<dyn Part>]) {
        *self.parent.borrow_mut() = Some(Rc::downgrade(&parts[5]));
    }
}

#[derive(Default)]
pub struct K13 {
    pub left: RefCell<Option<Rc<dyn Part>>>,
    pub right: RefCell<Option<Rc<dyn Part>>>,
    pub parent: RefCell<Option<Weak<dyn Part>>>,
    pub done: Cell<bool>,
}

impl Part for K13 {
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
        let mut r = x + 23;
        sink(13, r);
        self.each(&mut |ch| r = ch.walk(r));
        r
    }
}

impl K13 {
    pub fn link(&self, parts: &[Rc<dyn Part>]) {
        *self.parent.borrow_mut() = Some(Rc::downgrade(&parts[6]));
    }
}

#[derive(Default)]
pub struct K14 {
    pub left: RefCell<Option<Rc<dyn Part>>>,
    pub right: RefCell<Option<Rc<dyn Part>>>,
    pub parent: RefCell<Option<Weak<dyn Part>>>,
    pub done: Cell<bool>,
}

impl Part for K14 {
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
        let mut r = x + source(8);
        sink(14, r);
        self.each(&mut |ch| r = ch.walk(r));
        r
    }
}

impl K14 {
    pub fn link(&self, parts: &[Rc<dyn Part>]) {
        *self.parent.borrow_mut() = Some(Rc::downgrade(&parts[6]));
    }
}

#[derive(Default)]
pub struct K15 {
    pub left: RefCell<Option<Rc<dyn Part>>>,
    pub right: RefCell<Option<Rc<dyn Part>>>,
    pub parent: RefCell<Option<Weak<dyn Part>>>,
    pub done: Cell<bool>,
}

impl Part for K15 {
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
        let mut r = x + 25;
        sink(15, r);
        self.each(&mut |ch| r = ch.walk(r));
        r
    }
}

impl K15 {
    pub fn link(&self, parts: &[Rc<dyn Part>]) {
        *self.parent.borrow_mut() = Some(Rc::downgrade(&parts[7]));
    }
}

#[derive(Default)]
pub struct K16 {
    pub left: RefCell<Option<Rc<dyn Part>>>,
    pub right: RefCell<Option<Rc<dyn Part>>>,
    pub parent: RefCell<Option<Weak<dyn Part>>>,
    pub done: Cell<bool>,
}

impl Part for K16 {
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
        let mut r = x + source(9);
        sink(16, r);
        self.each(&mut |ch| r = ch.walk(r));
        r
    }
}

impl K16 {
    pub fn link(&self, parts: &[Rc<dyn Part>]) {
        *self.parent.borrow_mut() = Some(Rc::downgrade(&parts[7]));
    }
}

#[derive(Default)]
pub struct K17 {
    pub left: RefCell<Option<Rc<dyn Part>>>,
    pub right: RefCell<Option<Rc<dyn Part>>>,
    pub parent: RefCell<Option<Weak<dyn Part>>>,
    pub done: Cell<bool>,
}

impl Part for K17 {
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
        let mut r = x + 27;
        sink(17, r);
        self.each(&mut |ch| r = ch.walk(r));
        r
    }
}

impl K17 {
    pub fn link(&self, parts: &[Rc<dyn Part>]) {
        *self.parent.borrow_mut() = Some(Rc::downgrade(&parts[8]));
    }
}

#[derive(Default)]
pub struct K18 {
    pub left: RefCell<Option<Rc<dyn Part>>>,
    pub right: RefCell<Option<Rc<dyn Part>>>,
    pub parent: RefCell<Option<Weak<dyn Part>>>,
    pub done: Cell<bool>,
}

impl Part for K18 {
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
        let mut r = x + source(10);
        sink(18, r);
        self.each(&mut |ch| r = ch.walk(r));
        r
    }
}

impl K18 {
    pub fn link(&self, parts: &[Rc<dyn Part>]) {
        *self.parent.borrow_mut() = Some(Rc::downgrade(&parts[8]));
    }
}

#[derive(Default)]
pub struct K19 {
    pub left: RefCell<Option<Rc<dyn Part>>>,
    pub right: RefCell<Option<Rc<dyn Part>>>,
    pub parent: RefCell<Option<Weak<dyn Part>>>,
    pub done: Cell<bool>,
    pub spare: RefCell<i64>,
    pub own: i64,
}

impl Part for K19 {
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
        self.spare.replace(source(11));
        let mut r = x + 29;
        sink(19, self.own);
        self.each(&mut |ch| r = ch.walk(r));
        r
    }
}

impl K19 {
    pub fn link(&self, parts: &[Rc<dyn Part>]) {
        *self.parent.borrow_mut() = Some(Rc::downgrade(&parts[9]));
    }
}

#[derive(Default)]
pub struct K20 {
    pub left: RefCell<Option<Rc<dyn Part>>>,
    pub right: RefCell<Option<Rc<dyn Part>>>,
    pub parent: RefCell<Option<Weak<dyn Part>>>,
    pub done: Cell<bool>,
}

impl Part for K20 {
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
        let mut r = x + source(12);
        sink(20, r);
        self.each(&mut |ch| r = ch.walk(r));
        r
    }
}

impl K20 {
    pub fn link(&self, parts: &[Rc<dyn Part>]) {
        *self.parent.borrow_mut() = Some(Rc::downgrade(&parts[9]));
    }
}

#[derive(Default)]
pub struct K21 {
    pub left: RefCell<Option<Rc<dyn Part>>>,
    pub right: RefCell<Option<Rc<dyn Part>>>,
    pub parent: RefCell<Option<Weak<dyn Part>>>,
    pub done: Cell<bool>,
}

impl Part for K21 {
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
        let mut r = x + 31;
        sink(21, r);
        self.each(&mut |ch| r = ch.walk(r));
        r
    }
}

impl K21 {
    pub fn link(&self, parts: &[Rc<dyn Part>]) {
        *self.parent.borrow_mut() = Some(Rc::downgrade(&parts[10]));
    }
}

#[derive(Default)]
pub struct K22 {
    pub left: RefCell<Option<Rc<dyn Part>>>,
    pub right: RefCell<Option<Rc<dyn Part>>>,
    pub parent: RefCell<Option<Weak<dyn Part>>>,
    pub done: Cell<bool>,
}

impl Part for K22 {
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
        let mut r = x + source(13);
        sink(22, r);
        self.each(&mut |ch| r = ch.walk(r));
        r
    }
}

impl K22 {
    pub fn link(&self, parts: &[Rc<dyn Part>]) {
        *self.parent.borrow_mut() = Some(Rc::downgrade(&parts[10]));
    }
}

#[derive(Default)]
pub struct K23 {
    pub left: RefCell<Option<Rc<dyn Part>>>,
    pub right: RefCell<Option<Rc<dyn Part>>>,
    pub parent: RefCell<Option<Weak<dyn Part>>>,
    pub done: Cell<bool>,
}

impl Part for K23 {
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
        let mut r = x + 33;
        sink(23, r);
        self.each(&mut |ch| r = ch.walk(r));
        r
    }
}

impl K23 {
    pub fn link(&self, parts: &[Rc<dyn Part>]) {
        *self.parent.borrow_mut() = Some(Rc::downgrade(&parts[11]));
    }
}

#[derive(Default)]
pub struct K24 {
    pub left: RefCell<Option<Rc<dyn Part>>>,
    pub right: RefCell<Option<Rc<dyn Part>>>,
    pub parent: RefCell<Option<Weak<dyn Part>>>,
    pub done: Cell<bool>,
    pub spare: RefCell<i64>,
    pub own: i64,
}

impl Part for K24 {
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
        self.spare.replace(source(14));
        let mut r = x + 34;
        sink(24, self.own);
        self.each(&mut |ch| r = ch.walk(r));
        r
    }
}

impl K24 {
    pub fn link(&self, parts: &[Rc<dyn Part>]) {
        *self.parent.borrow_mut() = Some(Rc::downgrade(&parts[11]));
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
        *self.right.borrow_mut() = Some(parts[12].clone());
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
        *self.left.borrow_mut() = Some(parts[13].clone());
        *self.right.borrow_mut() = Some(parts[14].clone());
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
        *self.left.borrow_mut() = Some(parts[15].clone());
        *self.right.borrow_mut() = Some(parts[16].clone());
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
        *self.left.borrow_mut() = Some(parts[17].clone());
        *self.right.borrow_mut() = Some(parts[18].clone());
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
        *self.left.borrow_mut() = Some(parts[19].clone());
        *self.right.borrow_mut() = Some(parts[20].clone());
        *self.parent.borrow_mut() = Some(Rc::downgrade(&parts[4]));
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
        *self.left.borrow_mut() = Some(parts[21].clone());
        *self.right.borrow_mut() = Some(parts[22].clone());
        *self.parent.borrow_mut() = Some(Rc::downgrade(&parts[4]));
    }
}

#[derive(Default)]
pub struct S_K11 {
    pub left: RefCell<Option<Rc<dyn S_Part>>>,
    pub right: RefCell<Option<Rc<dyn S_Part>>>,
    pub parent: RefCell<Option<Weak<dyn S_Part>>>,
    pub done: Cell<bool>,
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
        let mut r = format!("{}{}", x, 21);
        sink_string(11, &r);
        self.each(&mut |ch| r = ch.walk(r.clone()));
        r
    }
}

impl S_K11 {
    pub fn link(&self, parts: &[Rc<dyn S_Part>]) {
        *self.left.borrow_mut() = Some(parts[23].clone());
        *self.right.borrow_mut() = Some(parts[24].clone());
        *self.parent.borrow_mut() = Some(Rc::downgrade(&parts[5]));
    }
}

#[derive(Default)]
pub struct S_K12 {
    pub left: RefCell<Option<Rc<dyn S_Part>>>,
    pub right: RefCell<Option<Rc<dyn S_Part>>>,
    pub parent: RefCell<Option<Weak<dyn S_Part>>>,
    pub done: Cell<bool>,
}

impl S_Part for S_K12 {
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
        let mut r = x + &source_string(7);
        sink_string(12, &r);
        self.each(&mut |ch| r = ch.walk(r.clone()));
        r
    }
}

impl S_K12 {
    pub fn link(&self, parts: &[Rc<dyn S_Part>]) {
        *self.parent.borrow_mut() = Some(Rc::downgrade(&parts[5]));
    }
}

#[derive(Default)]
pub struct S_K13 {
    pub left: RefCell<Option<Rc<dyn S_Part>>>,
    pub right: RefCell<Option<Rc<dyn S_Part>>>,
    pub parent: RefCell<Option<Weak<dyn S_Part>>>,
    pub done: Cell<bool>,
}

impl S_Part for S_K13 {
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
        let mut r = format!("{}{}", x, 23);
        sink_string(13, &r);
        self.each(&mut |ch| r = ch.walk(r.clone()));
        r
    }
}

impl S_K13 {
    pub fn link(&self, parts: &[Rc<dyn S_Part>]) {
        *self.parent.borrow_mut() = Some(Rc::downgrade(&parts[6]));
    }
}

#[derive(Default)]
pub struct S_K14 {
    pub left: RefCell<Option<Rc<dyn S_Part>>>,
    pub right: RefCell<Option<Rc<dyn S_Part>>>,
    pub parent: RefCell<Option<Weak<dyn S_Part>>>,
    pub done: Cell<bool>,
}

impl S_Part for S_K14 {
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
        let mut r = x + &source_string(8);
        sink_string(14, &r);
        self.each(&mut |ch| r = ch.walk(r.clone()));
        r
    }
}

impl S_K14 {
    pub fn link(&self, parts: &[Rc<dyn S_Part>]) {
        *self.parent.borrow_mut() = Some(Rc::downgrade(&parts[6]));
    }
}

#[derive(Default)]
pub struct S_K15 {
    pub left: RefCell<Option<Rc<dyn S_Part>>>,
    pub right: RefCell<Option<Rc<dyn S_Part>>>,
    pub parent: RefCell<Option<Weak<dyn S_Part>>>,
    pub done: Cell<bool>,
}

impl S_Part for S_K15 {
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
        let mut r = format!("{}{}", x, 25);
        sink_string(15, &r);
        self.each(&mut |ch| r = ch.walk(r.clone()));
        r
    }
}

impl S_K15 {
    pub fn link(&self, parts: &[Rc<dyn S_Part>]) {
        *self.parent.borrow_mut() = Some(Rc::downgrade(&parts[7]));
    }
}

#[derive(Default)]
pub struct S_K16 {
    pub left: RefCell<Option<Rc<dyn S_Part>>>,
    pub right: RefCell<Option<Rc<dyn S_Part>>>,
    pub parent: RefCell<Option<Weak<dyn S_Part>>>,
    pub done: Cell<bool>,
}

impl S_Part for S_K16 {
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
        let mut r = x + &source_string(9);
        sink_string(16, &r);
        self.each(&mut |ch| r = ch.walk(r.clone()));
        r
    }
}

impl S_K16 {
    pub fn link(&self, parts: &[Rc<dyn S_Part>]) {
        *self.parent.borrow_mut() = Some(Rc::downgrade(&parts[7]));
    }
}

#[derive(Default)]
pub struct S_K17 {
    pub left: RefCell<Option<Rc<dyn S_Part>>>,
    pub right: RefCell<Option<Rc<dyn S_Part>>>,
    pub parent: RefCell<Option<Weak<dyn S_Part>>>,
    pub done: Cell<bool>,
}

impl S_Part for S_K17 {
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
        let mut r = format!("{}{}", x, 27);
        sink_string(17, &r);
        self.each(&mut |ch| r = ch.walk(r.clone()));
        r
    }
}

impl S_K17 {
    pub fn link(&self, parts: &[Rc<dyn S_Part>]) {
        *self.parent.borrow_mut() = Some(Rc::downgrade(&parts[8]));
    }
}

#[derive(Default)]
pub struct S_K18 {
    pub left: RefCell<Option<Rc<dyn S_Part>>>,
    pub right: RefCell<Option<Rc<dyn S_Part>>>,
    pub parent: RefCell<Option<Weak<dyn S_Part>>>,
    pub done: Cell<bool>,
}

impl S_Part for S_K18 {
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
        let mut r = x + &source_string(10);
        sink_string(18, &r);
        self.each(&mut |ch| r = ch.walk(r.clone()));
        r
    }
}

impl S_K18 {
    pub fn link(&self, parts: &[Rc<dyn S_Part>]) {
        *self.parent.borrow_mut() = Some(Rc::downgrade(&parts[8]));
    }
}

#[derive(Default)]
pub struct S_K19 {
    pub left: RefCell<Option<Rc<dyn S_Part>>>,
    pub right: RefCell<Option<Rc<dyn S_Part>>>,
    pub parent: RefCell<Option<Weak<dyn S_Part>>>,
    pub done: Cell<bool>,
    pub spare: RefCell<String>,
    pub own: String,
}

impl S_Part for S_K19 {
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
        self.spare.replace(source_string(11));
        let mut r = format!("{}{}", x, 29);
        sink_string(19, &self.own);
        self.each(&mut |ch| r = ch.walk(r.clone()));
        r
    }
}

impl S_K19 {
    pub fn link(&self, parts: &[Rc<dyn S_Part>]) {
        *self.parent.borrow_mut() = Some(Rc::downgrade(&parts[9]));
    }
}

#[derive(Default)]
pub struct S_K20 {
    pub left: RefCell<Option<Rc<dyn S_Part>>>,
    pub right: RefCell<Option<Rc<dyn S_Part>>>,
    pub parent: RefCell<Option<Weak<dyn S_Part>>>,
    pub done: Cell<bool>,
}

impl S_Part for S_K20 {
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
        let mut r = x + &source_string(12);
        sink_string(20, &r);
        self.each(&mut |ch| r = ch.walk(r.clone()));
        r
    }
}

impl S_K20 {
    pub fn link(&self, parts: &[Rc<dyn S_Part>]) {
        *self.parent.borrow_mut() = Some(Rc::downgrade(&parts[9]));
    }
}

#[derive(Default)]
pub struct S_K21 {
    pub left: RefCell<Option<Rc<dyn S_Part>>>,
    pub right: RefCell<Option<Rc<dyn S_Part>>>,
    pub parent: RefCell<Option<Weak<dyn S_Part>>>,
    pub done: Cell<bool>,
}

impl S_Part for S_K21 {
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
        let mut r = format!("{}{}", x, 31);
        sink_string(21, &r);
        self.each(&mut |ch| r = ch.walk(r.clone()));
        r
    }
}

impl S_K21 {
    pub fn link(&self, parts: &[Rc<dyn S_Part>]) {
        *self.parent.borrow_mut() = Some(Rc::downgrade(&parts[10]));
    }
}

#[derive(Default)]
pub struct S_K22 {
    pub left: RefCell<Option<Rc<dyn S_Part>>>,
    pub right: RefCell<Option<Rc<dyn S_Part>>>,
    pub parent: RefCell<Option<Weak<dyn S_Part>>>,
    pub done: Cell<bool>,
}

impl S_Part for S_K22 {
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
        let mut r = x + &source_string(13);
        sink_string(22, &r);
        self.each(&mut |ch| r = ch.walk(r.clone()));
        r
    }
}

impl S_K22 {
    pub fn link(&self, parts: &[Rc<dyn S_Part>]) {
        *self.parent.borrow_mut() = Some(Rc::downgrade(&parts[10]));
    }
}

#[derive(Default)]
pub struct S_K23 {
    pub left: RefCell<Option<Rc<dyn S_Part>>>,
    pub right: RefCell<Option<Rc<dyn S_Part>>>,
    pub parent: RefCell<Option<Weak<dyn S_Part>>>,
    pub done: Cell<bool>,
}

impl S_Part for S_K23 {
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
        let mut r = format!("{}{}", x, 33);
        sink_string(23, &r);
        self.each(&mut |ch| r = ch.walk(r.clone()));
        r
    }
}

impl S_K23 {
    pub fn link(&self, parts: &[Rc<dyn S_Part>]) {
        *self.parent.borrow_mut() = Some(Rc::downgrade(&parts[11]));
    }
}

#[derive(Default)]
pub struct S_K24 {
    pub left: RefCell<Option<Rc<dyn S_Part>>>,
    pub right: RefCell<Option<Rc<dyn S_Part>>>,
    pub parent: RefCell<Option<Weak<dyn S_Part>>>,
    pub done: Cell<bool>,
    pub spare: RefCell<String>,
    pub own: String,
}

impl S_Part for S_K24 {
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
        self.spare.replace(source_string(14));
        let mut r = format!("{}{}", x, 34);
        sink_string(24, &self.own);
        self.each(&mut |ch| r = ch.walk(r.clone()));
        r
    }
}

impl S_K24 {
    pub fn link(&self, parts: &[Rc<dyn S_Part>]) {
        *self.parent.borrow_mut() = Some(Rc::downgrade(&parts[11]));
    }
}
