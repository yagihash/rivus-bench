use std::cell::RefCell;
use std::rc::Rc;

use crate::bench::{sink, source, sink_string, source_string};

#[derive(Default)]
pub struct Node10 {
    a0: i64,
    a1: i64,
    a2: i64,
    a3: i64,
    next: Option<Rc<RefCell<Node10>>>,
    later: Option<Box<dyn Fn()>>,
}

impl Node10 {
    fn read(this: &Rc<RefCell<Node10>>, other: &Rc<RefCell<Node10>>, left: i64) -> i64 {
        let a0 = this.borrow().a0;
        let a1 = this.borrow().a1;
        let a2 = this.borrow().a2;
        let a3 = this.borrow().a3;
        let nx = this.borrow().next.clone();
        let to = Rc::clone(other);
        let me = Rc::clone(this);
        other.borrow_mut().later = Some(Box::new(move || {
            to.borrow_mut().a0 = a0;
            to.borrow_mut().a1 = a1;
            to.borrow_mut().a2 = a2;
            to.borrow_mut().a3 = a3;
            me.borrow_mut().next = nx.clone();
        }));
        if left > 0 {
            Node10::read(other, &Rc::new(RefCell::new(Node10::default())), left - 1);
        }
        a0
    }
}

pub fn u10() {
    let k = source(20);
    let n = Rc::new(RefCell::new(Node10::default()));
    n.borrow_mut().a0 = k;
    n.borrow_mut().a1 = k;
    n.borrow_mut().a2 = k;
    n.borrow_mut().a3 = k;
    let j = source(21);
    let m = Rc::new(RefCell::new(Node10::default()));
    m.borrow_mut().a0 = j;
    m.borrow_mut().a1 = j;
    m.borrow_mut().a2 = j;
    m.borrow_mut().a3 = j;
    n.borrow_mut().next = Some(Rc::clone(&m));
    sink(10, Node10::read(&n, &n, 2));
}

#[derive(Default)]
pub struct s_Node10 {
    a0: String,
    a1: String,
    a2: String,
    a3: String,
    next: Option<Rc<RefCell<s_Node10>>>,
    later: Option<Box<dyn Fn()>>,
}

impl s_Node10 {
    fn read(this: &Rc<RefCell<s_Node10>>, other: &Rc<RefCell<s_Node10>>, left: i64) -> String {
        let a0 = this.borrow().a0.clone();
        let a1 = this.borrow().a1.clone();
        let a2 = this.borrow().a2.clone();
        let a3 = this.borrow().a3.clone();
        let nx = this.borrow().next.clone();
        let to = Rc::clone(other);
        let me = Rc::clone(this);
        let out = a0.clone();
        other.borrow_mut().later = Some(Box::new(move || {
            to.borrow_mut().a0 = a0.clone();
            to.borrow_mut().a1 = a1.clone();
            to.borrow_mut().a2 = a2.clone();
            to.borrow_mut().a3 = a3.clone();
            me.borrow_mut().next = nx.clone();
        }));
        if left > 0 {
            s_Node10::read(other, &Rc::new(RefCell::new(s_Node10::default())), left - 1);
        }
        out
    }
}

pub fn s_u10() {
    let k = source_string(20);
    let n = Rc::new(RefCell::new(s_Node10::default()));
    n.borrow_mut().a0 = k.clone();
    n.borrow_mut().a1 = k.clone();
    n.borrow_mut().a2 = k.clone();
    n.borrow_mut().a3 = k.clone();
    let j = source_string(21);
    let m = Rc::new(RefCell::new(s_Node10::default()));
    m.borrow_mut().a0 = j.clone();
    m.borrow_mut().a1 = j.clone();
    m.borrow_mut().a2 = j.clone();
    m.borrow_mut().a3 = j.clone();
    n.borrow_mut().next = Some(Rc::clone(&m));
    sink_string(10, &s_Node10::read(&n, &n, 2));
}

#[derive(Default)]
pub struct Node11 {
    a0: i64,
    a1: i64,
    a2: i64,
    a3: i64,
    next: Option<Rc<RefCell<Node11>>>,
    later: Option<Box<dyn Fn()>>,
}

impl Node11 {
    fn read(this: &Rc<RefCell<Node11>>, other: &Rc<RefCell<Node11>>, left: i64) -> i64 {
        let a0 = this.borrow().a0;
        let a1 = this.borrow().a1;
        let a2 = this.borrow().a2;
        let a3 = this.borrow().a3;
        let nx = this.borrow().next.clone();
        let to = Rc::clone(other);
        let me = Rc::clone(this);
        other.borrow_mut().later = Some(Box::new(move || {
            to.borrow_mut().a0 = a0;
            to.borrow_mut().a1 = a1;
            to.borrow_mut().a2 = a2;
            to.borrow_mut().a3 = a3;
            me.borrow_mut().next = nx.clone();
        }));
        if left > 0 {
            Node11::read(other, &Rc::new(RefCell::new(Node11::default())), left - 1);
        }
        a0
    }
}

pub fn u11() {
    let k = source(22);
    let n = Rc::new(RefCell::new(Node11::default()));
    n.borrow_mut().a0 = k;
    n.borrow_mut().a1 = k;
    n.borrow_mut().a2 = k;
    n.borrow_mut().a3 = k;
    let j = source(23);
    let m = Rc::new(RefCell::new(Node11::default()));
    m.borrow_mut().a0 = j;
    m.borrow_mut().a1 = j;
    m.borrow_mut().a2 = j;
    m.borrow_mut().a3 = j;
    n.borrow_mut().next = Some(Rc::clone(&m));
    sink(11, Node11::read(&n, &n, 2));
}

#[derive(Default)]
pub struct s_Node11 {
    a0: String,
    a1: String,
    a2: String,
    a3: String,
    next: Option<Rc<RefCell<s_Node11>>>,
    later: Option<Box<dyn Fn()>>,
}

impl s_Node11 {
    fn read(this: &Rc<RefCell<s_Node11>>, other: &Rc<RefCell<s_Node11>>, left: i64) -> String {
        let a0 = this.borrow().a0.clone();
        let a1 = this.borrow().a1.clone();
        let a2 = this.borrow().a2.clone();
        let a3 = this.borrow().a3.clone();
        let nx = this.borrow().next.clone();
        let to = Rc::clone(other);
        let me = Rc::clone(this);
        let out = a0.clone();
        other.borrow_mut().later = Some(Box::new(move || {
            to.borrow_mut().a0 = a0.clone();
            to.borrow_mut().a1 = a1.clone();
            to.borrow_mut().a2 = a2.clone();
            to.borrow_mut().a3 = a3.clone();
            me.borrow_mut().next = nx.clone();
        }));
        if left > 0 {
            s_Node11::read(other, &Rc::new(RefCell::new(s_Node11::default())), left - 1);
        }
        out
    }
}

pub fn s_u11() {
    let k = source_string(22);
    let n = Rc::new(RefCell::new(s_Node11::default()));
    n.borrow_mut().a0 = k.clone();
    n.borrow_mut().a1 = k.clone();
    n.borrow_mut().a2 = k.clone();
    n.borrow_mut().a3 = k.clone();
    let j = source_string(23);
    let m = Rc::new(RefCell::new(s_Node11::default()));
    m.borrow_mut().a0 = j.clone();
    m.borrow_mut().a1 = j.clone();
    m.borrow_mut().a2 = j.clone();
    m.borrow_mut().a3 = j.clone();
    n.borrow_mut().next = Some(Rc::clone(&m));
    sink_string(11, &s_Node11::read(&n, &n, 2));
}
