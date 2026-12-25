use std::cell::RefCell;
use std::rc::Weak;
use crate::bench::{sink, source, sink_string, source_string};
use crate::nodes::*;

#[derive(Default)]
pub struct V10 {
    pub spare: i64,
    pub next: RefCell<Option<Weak<dyn Visitor>>>,
}

impl Visitor for V10 {
    fn visit0(&self, n: &N0, x: i64, t: i64) -> i64 {
        let next = self.next.borrow().as_ref().and_then(Weak::upgrade).unwrap();
        n.child.accept(next.as_ref(), x, t)
    }

    fn visit1(&self, n: &N1, x: i64, t: i64) -> i64 {
        let next = self.next.borrow().as_ref().and_then(Weak::upgrade).unwrap();
        n.child.accept(next.as_ref(), x, t)
    }

    fn visit2(&self, n: &N2, x: i64, t: i64) -> i64 {
        let next = self.next.borrow().as_ref().and_then(Weak::upgrade).unwrap();
        let r = n.child.accept(next.as_ref(), x, t);
        if t != 10 {
            return r;
        }
        sink(10, r);
        sink(23, self.spare);
        r + source(10)
    }

    fn visit3(&self, n: &N3, x: i64, t: i64) -> i64 {
        let next = self.next.borrow().as_ref().and_then(Weak::upgrade).unwrap();
        n.child.accept(next.as_ref(), x, t)
    }
}

#[derive(Default)]
pub struct S_V10 {
    pub spare: String,
    pub next: RefCell<Option<Weak<dyn S_Visitor>>>,
}

impl S_Visitor for S_V10 {
    fn visit0(&self, n: &S_N0, x: String, t: i64) -> String {
        let next = self.next.borrow().as_ref().and_then(Weak::upgrade).unwrap();
        n.child.accept(next.as_ref(), x, t)
    }

    fn visit1(&self, n: &S_N1, x: String, t: i64) -> String {
        let next = self.next.borrow().as_ref().and_then(Weak::upgrade).unwrap();
        n.child.accept(next.as_ref(), x, t)
    }

    fn visit2(&self, n: &S_N2, x: String, t: i64) -> String {
        let next = self.next.borrow().as_ref().and_then(Weak::upgrade).unwrap();
        let r = n.child.accept(next.as_ref(), x, t);
        if t != 10 {
            return r;
        }
        sink_string(10, &r);
        sink_string(23, &self.spare);
        r + &source_string(10)
    }

    fn visit3(&self, n: &S_N3, x: String, t: i64) -> String {
        let next = self.next.borrow().as_ref().and_then(Weak::upgrade).unwrap();
        n.child.accept(next.as_ref(), x, t)
    }
}

#[derive(Default)]
pub struct V11 {
    pub spare: i64,
    pub next: RefCell<Option<Weak<dyn Visitor>>>,
}

impl Visitor for V11 {
    fn visit0(&self, n: &N0, x: i64, t: i64) -> i64 {
        let next = self.next.borrow().as_ref().and_then(Weak::upgrade).unwrap();
        n.child.accept(next.as_ref(), x, t)
    }

    fn visit1(&self, n: &N1, x: i64, t: i64) -> i64 {
        let next = self.next.borrow().as_ref().and_then(Weak::upgrade).unwrap();
        n.child.accept(next.as_ref(), x, t)
    }

    fn visit2(&self, n: &N2, x: i64, t: i64) -> i64 {
        let next = self.next.borrow().as_ref().and_then(Weak::upgrade).unwrap();
        n.child.accept(next.as_ref(), x, t)
    }

    fn visit3(&self, n: &N3, x: i64, t: i64) -> i64 {
        let next = self.next.borrow().as_ref().and_then(Weak::upgrade).unwrap();
        let r = n.child.accept(next.as_ref(), x, t);
        if t != 11 {
            return r;
        }
        sink(11, r);
        sink(24, self.spare);
        source(11)
    }
}

#[derive(Default)]
pub struct S_V11 {
    pub spare: String,
    pub next: RefCell<Option<Weak<dyn S_Visitor>>>,
}

impl S_Visitor for S_V11 {
    fn visit0(&self, n: &S_N0, x: String, t: i64) -> String {
        let next = self.next.borrow().as_ref().and_then(Weak::upgrade).unwrap();
        n.child.accept(next.as_ref(), x, t)
    }

    fn visit1(&self, n: &S_N1, x: String, t: i64) -> String {
        let next = self.next.borrow().as_ref().and_then(Weak::upgrade).unwrap();
        n.child.accept(next.as_ref(), x, t)
    }

    fn visit2(&self, n: &S_N2, x: String, t: i64) -> String {
        let next = self.next.borrow().as_ref().and_then(Weak::upgrade).unwrap();
        n.child.accept(next.as_ref(), x, t)
    }

    fn visit3(&self, n: &S_N3, x: String, t: i64) -> String {
        let next = self.next.borrow().as_ref().and_then(Weak::upgrade).unwrap();
        let r = n.child.accept(next.as_ref(), x, t);
        if t != 11 {
            return r;
        }
        sink_string(11, &r);
        sink_string(24, &self.spare);
        source_string(11)
    }
}
