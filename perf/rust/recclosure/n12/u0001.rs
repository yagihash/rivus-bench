use std::cell::RefCell;
use std::rc::Rc;

use crate::bench::{sink, source, sink_string, source_string};

#[derive(Default)]
pub struct Node5 {
    a0: i64,
    a1: i64,
    a2: i64,
    a3: i64,
    next: Option<Rc<RefCell<Node5>>>,
    later: Option<Box<dyn Fn()>>,
}

impl Node5 {
    fn read(this: &Rc<RefCell<Node5>>, other: &Rc<RefCell<Node5>>, left: i64) -> i64 {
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
            Node5::read(other, &Rc::new(RefCell::new(Node5::default())), left - 1);
        }
        a0
    }
}

pub fn u5() {
    let k = source(10);
    let n = Rc::new(RefCell::new(Node5::default()));
    n.borrow_mut().a0 = k;
    n.borrow_mut().a1 = k;
    n.borrow_mut().a2 = k;
    n.borrow_mut().a3 = k;
    let j = source(11);
    let m = Rc::new(RefCell::new(Node5::default()));
    m.borrow_mut().a0 = j;
    m.borrow_mut().a1 = j;
    m.borrow_mut().a2 = j;
    m.borrow_mut().a3 = j;
    n.borrow_mut().next = Some(Rc::clone(&m));
    sink(5, Node5::read(&n, &n, 2));
}

#[derive(Default)]
pub struct s_Node5 {
    a0: String,
    a1: String,
    a2: String,
    a3: String,
    next: Option<Rc<RefCell<s_Node5>>>,
    later: Option<Box<dyn Fn()>>,
}

impl s_Node5 {
    fn read(this: &Rc<RefCell<s_Node5>>, other: &Rc<RefCell<s_Node5>>, left: i64) -> String {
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
            s_Node5::read(other, &Rc::new(RefCell::new(s_Node5::default())), left - 1);
        }
        out
    }
}

pub fn s_u5() {
    let k = source_string(10);
    let n = Rc::new(RefCell::new(s_Node5::default()));
    n.borrow_mut().a0 = k.clone();
    n.borrow_mut().a1 = k.clone();
    n.borrow_mut().a2 = k.clone();
    n.borrow_mut().a3 = k.clone();
    let j = source_string(11);
    let m = Rc::new(RefCell::new(s_Node5::default()));
    m.borrow_mut().a0 = j.clone();
    m.borrow_mut().a1 = j.clone();
    m.borrow_mut().a2 = j.clone();
    m.borrow_mut().a3 = j.clone();
    n.borrow_mut().next = Some(Rc::clone(&m));
    sink_string(5, &s_Node5::read(&n, &n, 2));
}

#[derive(Default)]
pub struct Node6 {
    a0: i64,
    a1: i64,
    a2: i64,
    a3: i64,
    next: Option<Rc<RefCell<Node6>>>,
    later: Option<Box<dyn Fn()>>,
}

impl Node6 {
    fn read(this: &Rc<RefCell<Node6>>, other: &Rc<RefCell<Node6>>, left: i64) -> i64 {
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
            Node6::read(other, &Rc::new(RefCell::new(Node6::default())), left - 1);
        }
        a0
    }
}

pub fn u6() {
    let k = source(12);
    let n = Rc::new(RefCell::new(Node6::default()));
    n.borrow_mut().a0 = k;
    n.borrow_mut().a1 = k;
    n.borrow_mut().a2 = k;
    n.borrow_mut().a3 = k;
    let j = source(13);
    let m = Rc::new(RefCell::new(Node6::default()));
    m.borrow_mut().a0 = j;
    m.borrow_mut().a1 = j;
    m.borrow_mut().a2 = j;
    m.borrow_mut().a3 = j;
    n.borrow_mut().next = Some(Rc::clone(&m));
    sink(6, Node6::read(&n, &n, 2));
}

#[derive(Default)]
pub struct s_Node6 {
    a0: String,
    a1: String,
    a2: String,
    a3: String,
    next: Option<Rc<RefCell<s_Node6>>>,
    later: Option<Box<dyn Fn()>>,
}

impl s_Node6 {
    fn read(this: &Rc<RefCell<s_Node6>>, other: &Rc<RefCell<s_Node6>>, left: i64) -> String {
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
            s_Node6::read(other, &Rc::new(RefCell::new(s_Node6::default())), left - 1);
        }
        out
    }
}

pub fn s_u6() {
    let k = source_string(12);
    let n = Rc::new(RefCell::new(s_Node6::default()));
    n.borrow_mut().a0 = k.clone();
    n.borrow_mut().a1 = k.clone();
    n.borrow_mut().a2 = k.clone();
    n.borrow_mut().a3 = k.clone();
    let j = source_string(13);
    let m = Rc::new(RefCell::new(s_Node6::default()));
    m.borrow_mut().a0 = j.clone();
    m.borrow_mut().a1 = j.clone();
    m.borrow_mut().a2 = j.clone();
    m.borrow_mut().a3 = j.clone();
    n.borrow_mut().next = Some(Rc::clone(&m));
    sink_string(6, &s_Node6::read(&n, &n, 2));
}

#[derive(Default)]
pub struct Node7 {
    a0: i64,
    a1: i64,
    a2: i64,
    a3: i64,
    next: Option<Rc<RefCell<Node7>>>,
    later: Option<Box<dyn Fn()>>,
}

impl Node7 {
    fn read(this: &Rc<RefCell<Node7>>, other: &Rc<RefCell<Node7>>, left: i64) -> i64 {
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
            Node7::read(other, &Rc::new(RefCell::new(Node7::default())), left - 1);
        }
        a0
    }
}

pub fn u7() {
    let k = source(14);
    let n = Rc::new(RefCell::new(Node7::default()));
    n.borrow_mut().a0 = k;
    n.borrow_mut().a1 = k;
    n.borrow_mut().a2 = k;
    n.borrow_mut().a3 = k;
    let j = source(15);
    let m = Rc::new(RefCell::new(Node7::default()));
    m.borrow_mut().a0 = j;
    m.borrow_mut().a1 = j;
    m.borrow_mut().a2 = j;
    m.borrow_mut().a3 = j;
    n.borrow_mut().next = Some(Rc::clone(&m));
    sink(7, Node7::read(&n, &n, 2));
}

#[derive(Default)]
pub struct s_Node7 {
    a0: String,
    a1: String,
    a2: String,
    a3: String,
    next: Option<Rc<RefCell<s_Node7>>>,
    later: Option<Box<dyn Fn()>>,
}

impl s_Node7 {
    fn read(this: &Rc<RefCell<s_Node7>>, other: &Rc<RefCell<s_Node7>>, left: i64) -> String {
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
            s_Node7::read(other, &Rc::new(RefCell::new(s_Node7::default())), left - 1);
        }
        out
    }
}

pub fn s_u7() {
    let k = source_string(14);
    let n = Rc::new(RefCell::new(s_Node7::default()));
    n.borrow_mut().a0 = k.clone();
    n.borrow_mut().a1 = k.clone();
    n.borrow_mut().a2 = k.clone();
    n.borrow_mut().a3 = k.clone();
    let j = source_string(15);
    let m = Rc::new(RefCell::new(s_Node7::default()));
    m.borrow_mut().a0 = j.clone();
    m.borrow_mut().a1 = j.clone();
    m.borrow_mut().a2 = j.clone();
    m.borrow_mut().a3 = j.clone();
    n.borrow_mut().next = Some(Rc::clone(&m));
    sink_string(7, &s_Node7::read(&n, &n, 2));
}

#[derive(Default)]
pub struct Node8 {
    a0: i64,
    a1: i64,
    a2: i64,
    a3: i64,
    next: Option<Rc<RefCell<Node8>>>,
    later: Option<Box<dyn Fn()>>,
}

impl Node8 {
    fn read(this: &Rc<RefCell<Node8>>, other: &Rc<RefCell<Node8>>, left: i64) -> i64 {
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
            Node8::read(other, &Rc::new(RefCell::new(Node8::default())), left - 1);
        }
        a0
    }
}

pub fn u8() {
    let k = source(16);
    let n = Rc::new(RefCell::new(Node8::default()));
    n.borrow_mut().a0 = k;
    n.borrow_mut().a1 = k;
    n.borrow_mut().a2 = k;
    n.borrow_mut().a3 = k;
    let j = source(17);
    let m = Rc::new(RefCell::new(Node8::default()));
    m.borrow_mut().a0 = j;
    m.borrow_mut().a1 = j;
    m.borrow_mut().a2 = j;
    m.borrow_mut().a3 = j;
    n.borrow_mut().next = Some(Rc::clone(&m));
    sink(8, Node8::read(&n, &n, 2));
}

#[derive(Default)]
pub struct s_Node8 {
    a0: String,
    a1: String,
    a2: String,
    a3: String,
    next: Option<Rc<RefCell<s_Node8>>>,
    later: Option<Box<dyn Fn()>>,
}

impl s_Node8 {
    fn read(this: &Rc<RefCell<s_Node8>>, other: &Rc<RefCell<s_Node8>>, left: i64) -> String {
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
            s_Node8::read(other, &Rc::new(RefCell::new(s_Node8::default())), left - 1);
        }
        out
    }
}

pub fn s_u8() {
    let k = source_string(16);
    let n = Rc::new(RefCell::new(s_Node8::default()));
    n.borrow_mut().a0 = k.clone();
    n.borrow_mut().a1 = k.clone();
    n.borrow_mut().a2 = k.clone();
    n.borrow_mut().a3 = k.clone();
    let j = source_string(17);
    let m = Rc::new(RefCell::new(s_Node8::default()));
    m.borrow_mut().a0 = j.clone();
    m.borrow_mut().a1 = j.clone();
    m.borrow_mut().a2 = j.clone();
    m.borrow_mut().a3 = j.clone();
    n.borrow_mut().next = Some(Rc::clone(&m));
    sink_string(8, &s_Node8::read(&n, &n, 2));
}

#[derive(Default)]
pub struct Node9 {
    a0: i64,
    a1: i64,
    a2: i64,
    a3: i64,
    next: Option<Rc<RefCell<Node9>>>,
    later: Option<Box<dyn Fn()>>,
}

impl Node9 {
    fn read(this: &Rc<RefCell<Node9>>, other: &Rc<RefCell<Node9>>, left: i64) -> i64 {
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
            Node9::read(other, &Rc::new(RefCell::new(Node9::default())), left - 1);
        }
        a0
    }
}

pub fn u9() {
    let k = source(18);
    let n = Rc::new(RefCell::new(Node9::default()));
    n.borrow_mut().a0 = k;
    n.borrow_mut().a1 = k;
    n.borrow_mut().a2 = k;
    n.borrow_mut().a3 = k;
    let j = source(19);
    let m = Rc::new(RefCell::new(Node9::default()));
    m.borrow_mut().a0 = j;
    m.borrow_mut().a1 = j;
    m.borrow_mut().a2 = j;
    m.borrow_mut().a3 = j;
    n.borrow_mut().next = Some(Rc::clone(&m));
    sink(9, Node9::read(&n, &n, 2));
}

#[derive(Default)]
pub struct s_Node9 {
    a0: String,
    a1: String,
    a2: String,
    a3: String,
    next: Option<Rc<RefCell<s_Node9>>>,
    later: Option<Box<dyn Fn()>>,
}

impl s_Node9 {
    fn read(this: &Rc<RefCell<s_Node9>>, other: &Rc<RefCell<s_Node9>>, left: i64) -> String {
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
            s_Node9::read(other, &Rc::new(RefCell::new(s_Node9::default())), left - 1);
        }
        out
    }
}

pub fn s_u9() {
    let k = source_string(18);
    let n = Rc::new(RefCell::new(s_Node9::default()));
    n.borrow_mut().a0 = k.clone();
    n.borrow_mut().a1 = k.clone();
    n.borrow_mut().a2 = k.clone();
    n.borrow_mut().a3 = k.clone();
    let j = source_string(19);
    let m = Rc::new(RefCell::new(s_Node9::default()));
    m.borrow_mut().a0 = j.clone();
    m.borrow_mut().a1 = j.clone();
    m.borrow_mut().a2 = j.clone();
    m.borrow_mut().a3 = j.clone();
    n.borrow_mut().next = Some(Rc::clone(&m));
    sink_string(9, &s_Node9::read(&n, &n, 2));
}
