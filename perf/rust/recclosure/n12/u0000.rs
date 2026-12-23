use std::cell::RefCell;
use std::rc::Rc;

use crate::bench::{sink, source, sink_string, source_string};

#[derive(Default)]
pub struct Node0 {
    a0: i64,
    a1: i64,
    a2: i64,
    a3: i64,
    next: Option<Rc<RefCell<Node0>>>,
    later: Option<Box<dyn Fn()>>,
}

impl Node0 {
    fn read(this: &Rc<RefCell<Node0>>, other: &Rc<RefCell<Node0>>, left: i64) -> i64 {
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
            Node0::read(other, &Rc::new(RefCell::new(Node0::default())), left - 1);
        }
        a0
    }
}

pub fn u0() {
    let k = source(0);
    let n = Rc::new(RefCell::new(Node0::default()));
    n.borrow_mut().a0 = k;
    n.borrow_mut().a1 = k;
    n.borrow_mut().a2 = k;
    n.borrow_mut().a3 = k;
    let j = source(1);
    let m = Rc::new(RefCell::new(Node0::default()));
    m.borrow_mut().a0 = j;
    m.borrow_mut().a1 = j;
    m.borrow_mut().a2 = j;
    m.borrow_mut().a3 = j;
    n.borrow_mut().next = Some(Rc::clone(&m));
    sink(0, Node0::read(&n, &n, 2));
}

#[derive(Default)]
pub struct s_Node0 {
    a0: String,
    a1: String,
    a2: String,
    a3: String,
    next: Option<Rc<RefCell<s_Node0>>>,
    later: Option<Box<dyn Fn()>>,
}

impl s_Node0 {
    fn read(this: &Rc<RefCell<s_Node0>>, other: &Rc<RefCell<s_Node0>>, left: i64) -> String {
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
            s_Node0::read(other, &Rc::new(RefCell::new(s_Node0::default())), left - 1);
        }
        out
    }
}

pub fn s_u0() {
    let k = source_string(0);
    let n = Rc::new(RefCell::new(s_Node0::default()));
    n.borrow_mut().a0 = k.clone();
    n.borrow_mut().a1 = k.clone();
    n.borrow_mut().a2 = k.clone();
    n.borrow_mut().a3 = k.clone();
    let j = source_string(1);
    let m = Rc::new(RefCell::new(s_Node0::default()));
    m.borrow_mut().a0 = j.clone();
    m.borrow_mut().a1 = j.clone();
    m.borrow_mut().a2 = j.clone();
    m.borrow_mut().a3 = j.clone();
    n.borrow_mut().next = Some(Rc::clone(&m));
    sink_string(0, &s_Node0::read(&n, &n, 2));
}

#[derive(Default)]
pub struct Node1 {
    a0: i64,
    a1: i64,
    a2: i64,
    a3: i64,
    next: Option<Rc<RefCell<Node1>>>,
    later: Option<Box<dyn Fn()>>,
}

impl Node1 {
    fn read(this: &Rc<RefCell<Node1>>, other: &Rc<RefCell<Node1>>, left: i64) -> i64 {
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
            Node1::read(other, &Rc::new(RefCell::new(Node1::default())), left - 1);
        }
        a0
    }
}

pub fn u1() {
    let k = source(2);
    let n = Rc::new(RefCell::new(Node1::default()));
    n.borrow_mut().a0 = k;
    n.borrow_mut().a1 = k;
    n.borrow_mut().a2 = k;
    n.borrow_mut().a3 = k;
    let j = source(3);
    let m = Rc::new(RefCell::new(Node1::default()));
    m.borrow_mut().a0 = j;
    m.borrow_mut().a1 = j;
    m.borrow_mut().a2 = j;
    m.borrow_mut().a3 = j;
    n.borrow_mut().next = Some(Rc::clone(&m));
    sink(1, Node1::read(&n, &n, 2));
}

#[derive(Default)]
pub struct s_Node1 {
    a0: String,
    a1: String,
    a2: String,
    a3: String,
    next: Option<Rc<RefCell<s_Node1>>>,
    later: Option<Box<dyn Fn()>>,
}

impl s_Node1 {
    fn read(this: &Rc<RefCell<s_Node1>>, other: &Rc<RefCell<s_Node1>>, left: i64) -> String {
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
            s_Node1::read(other, &Rc::new(RefCell::new(s_Node1::default())), left - 1);
        }
        out
    }
}

pub fn s_u1() {
    let k = source_string(2);
    let n = Rc::new(RefCell::new(s_Node1::default()));
    n.borrow_mut().a0 = k.clone();
    n.borrow_mut().a1 = k.clone();
    n.borrow_mut().a2 = k.clone();
    n.borrow_mut().a3 = k.clone();
    let j = source_string(3);
    let m = Rc::new(RefCell::new(s_Node1::default()));
    m.borrow_mut().a0 = j.clone();
    m.borrow_mut().a1 = j.clone();
    m.borrow_mut().a2 = j.clone();
    m.borrow_mut().a3 = j.clone();
    n.borrow_mut().next = Some(Rc::clone(&m));
    sink_string(1, &s_Node1::read(&n, &n, 2));
}

#[derive(Default)]
pub struct Node2 {
    a0: i64,
    a1: i64,
    a2: i64,
    a3: i64,
    next: Option<Rc<RefCell<Node2>>>,
    later: Option<Box<dyn Fn()>>,
}

impl Node2 {
    fn read(this: &Rc<RefCell<Node2>>, other: &Rc<RefCell<Node2>>, left: i64) -> i64 {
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
            Node2::read(other, &Rc::new(RefCell::new(Node2::default())), left - 1);
        }
        a0
    }
}

pub fn u2() {
    let k = source(4);
    let n = Rc::new(RefCell::new(Node2::default()));
    n.borrow_mut().a0 = k;
    n.borrow_mut().a1 = k;
    n.borrow_mut().a2 = k;
    n.borrow_mut().a3 = k;
    let j = source(5);
    let m = Rc::new(RefCell::new(Node2::default()));
    m.borrow_mut().a0 = j;
    m.borrow_mut().a1 = j;
    m.borrow_mut().a2 = j;
    m.borrow_mut().a3 = j;
    n.borrow_mut().next = Some(Rc::clone(&m));
    sink(2, Node2::read(&n, &n, 2));
}

#[derive(Default)]
pub struct s_Node2 {
    a0: String,
    a1: String,
    a2: String,
    a3: String,
    next: Option<Rc<RefCell<s_Node2>>>,
    later: Option<Box<dyn Fn()>>,
}

impl s_Node2 {
    fn read(this: &Rc<RefCell<s_Node2>>, other: &Rc<RefCell<s_Node2>>, left: i64) -> String {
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
            s_Node2::read(other, &Rc::new(RefCell::new(s_Node2::default())), left - 1);
        }
        out
    }
}

pub fn s_u2() {
    let k = source_string(4);
    let n = Rc::new(RefCell::new(s_Node2::default()));
    n.borrow_mut().a0 = k.clone();
    n.borrow_mut().a1 = k.clone();
    n.borrow_mut().a2 = k.clone();
    n.borrow_mut().a3 = k.clone();
    let j = source_string(5);
    let m = Rc::new(RefCell::new(s_Node2::default()));
    m.borrow_mut().a0 = j.clone();
    m.borrow_mut().a1 = j.clone();
    m.borrow_mut().a2 = j.clone();
    m.borrow_mut().a3 = j.clone();
    n.borrow_mut().next = Some(Rc::clone(&m));
    sink_string(2, &s_Node2::read(&n, &n, 2));
}

#[derive(Default)]
pub struct Node3 {
    a0: i64,
    a1: i64,
    a2: i64,
    a3: i64,
    next: Option<Rc<RefCell<Node3>>>,
    later: Option<Box<dyn Fn()>>,
}

impl Node3 {
    fn read(this: &Rc<RefCell<Node3>>, other: &Rc<RefCell<Node3>>, left: i64) -> i64 {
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
            Node3::read(other, &Rc::new(RefCell::new(Node3::default())), left - 1);
        }
        a0
    }
}

pub fn u3() {
    let k = source(6);
    let n = Rc::new(RefCell::new(Node3::default()));
    n.borrow_mut().a0 = k;
    n.borrow_mut().a1 = k;
    n.borrow_mut().a2 = k;
    n.borrow_mut().a3 = k;
    let j = source(7);
    let m = Rc::new(RefCell::new(Node3::default()));
    m.borrow_mut().a0 = j;
    m.borrow_mut().a1 = j;
    m.borrow_mut().a2 = j;
    m.borrow_mut().a3 = j;
    n.borrow_mut().next = Some(Rc::clone(&m));
    sink(3, Node3::read(&n, &n, 2));
}

#[derive(Default)]
pub struct s_Node3 {
    a0: String,
    a1: String,
    a2: String,
    a3: String,
    next: Option<Rc<RefCell<s_Node3>>>,
    later: Option<Box<dyn Fn()>>,
}

impl s_Node3 {
    fn read(this: &Rc<RefCell<s_Node3>>, other: &Rc<RefCell<s_Node3>>, left: i64) -> String {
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
            s_Node3::read(other, &Rc::new(RefCell::new(s_Node3::default())), left - 1);
        }
        out
    }
}

pub fn s_u3() {
    let k = source_string(6);
    let n = Rc::new(RefCell::new(s_Node3::default()));
    n.borrow_mut().a0 = k.clone();
    n.borrow_mut().a1 = k.clone();
    n.borrow_mut().a2 = k.clone();
    n.borrow_mut().a3 = k.clone();
    let j = source_string(7);
    let m = Rc::new(RefCell::new(s_Node3::default()));
    m.borrow_mut().a0 = j.clone();
    m.borrow_mut().a1 = j.clone();
    m.borrow_mut().a2 = j.clone();
    m.borrow_mut().a3 = j.clone();
    n.borrow_mut().next = Some(Rc::clone(&m));
    sink_string(3, &s_Node3::read(&n, &n, 2));
}

#[derive(Default)]
pub struct Node4 {
    a0: i64,
    a1: i64,
    a2: i64,
    a3: i64,
    next: Option<Rc<RefCell<Node4>>>,
    later: Option<Box<dyn Fn()>>,
}

impl Node4 {
    fn read(this: &Rc<RefCell<Node4>>, other: &Rc<RefCell<Node4>>, left: i64) -> i64 {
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
            Node4::read(other, &Rc::new(RefCell::new(Node4::default())), left - 1);
        }
        a0
    }
}

pub fn u4() {
    let k = source(8);
    let n = Rc::new(RefCell::new(Node4::default()));
    n.borrow_mut().a0 = k;
    n.borrow_mut().a1 = k;
    n.borrow_mut().a2 = k;
    n.borrow_mut().a3 = k;
    let j = source(9);
    let m = Rc::new(RefCell::new(Node4::default()));
    m.borrow_mut().a0 = j;
    m.borrow_mut().a1 = j;
    m.borrow_mut().a2 = j;
    m.borrow_mut().a3 = j;
    n.borrow_mut().next = Some(Rc::clone(&m));
    sink(4, Node4::read(&n, &n, 2));
}

#[derive(Default)]
pub struct s_Node4 {
    a0: String,
    a1: String,
    a2: String,
    a3: String,
    next: Option<Rc<RefCell<s_Node4>>>,
    later: Option<Box<dyn Fn()>>,
}

impl s_Node4 {
    fn read(this: &Rc<RefCell<s_Node4>>, other: &Rc<RefCell<s_Node4>>, left: i64) -> String {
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
            s_Node4::read(other, &Rc::new(RefCell::new(s_Node4::default())), left - 1);
        }
        out
    }
}

pub fn s_u4() {
    let k = source_string(8);
    let n = Rc::new(RefCell::new(s_Node4::default()));
    n.borrow_mut().a0 = k.clone();
    n.borrow_mut().a1 = k.clone();
    n.borrow_mut().a2 = k.clone();
    n.borrow_mut().a3 = k.clone();
    let j = source_string(9);
    let m = Rc::new(RefCell::new(s_Node4::default()));
    m.borrow_mut().a0 = j.clone();
    m.borrow_mut().a1 = j.clone();
    m.borrow_mut().a2 = j.clone();
    m.borrow_mut().a3 = j.clone();
    n.borrow_mut().next = Some(Rc::clone(&m));
    sink_string(4, &s_Node4::read(&n, &n, 2));
}
