use std::cell::{Cell, RefCell};
use std::rc::Rc;
use crate::hub::{Hub, S_Hub};

pub struct Obj0 {
    pub next: Option<Box<Obj0>>,
    pub val: Cell<i64>,
    pub spare: Cell<i64>,
}

pub fn hook0(h: &Hub, o: Rc<Obj0>) {
    h.add(Rc::new(move |x: i64| o.next.as_ref().unwrap().next.as_ref().unwrap().next.as_ref().unwrap().val.set(x)));
}

pub struct S_Obj0 {
    pub next: Option<Box<S_Obj0>>,
    pub val: RefCell<String>,
    pub spare: RefCell<String>,
}

pub fn s_hook0(h: &S_Hub, o: Rc<S_Obj0>) {
    h.add(Rc::new(move |x: String| *o.next.as_ref().unwrap().next.as_ref().unwrap().next.as_ref().unwrap().val.borrow_mut() = x));
}

pub struct Obj1 {
    pub next: Option<Box<Obj1>>,
    pub val: Cell<i64>,
    pub spare: Cell<i64>,
}

pub fn hook1(h: &Hub, o: Rc<Obj1>) {
    h.add(Rc::new(move |x: i64| o.next.as_ref().unwrap().next.as_ref().unwrap().next.as_ref().unwrap().val.set(x)));
}

pub struct S_Obj1 {
    pub next: Option<Box<S_Obj1>>,
    pub val: RefCell<String>,
    pub spare: RefCell<String>,
}

pub fn s_hook1(h: &S_Hub, o: Rc<S_Obj1>) {
    h.add(Rc::new(move |x: String| *o.next.as_ref().unwrap().next.as_ref().unwrap().next.as_ref().unwrap().val.borrow_mut() = x));
}

pub struct Obj2 {
    pub next: Option<Box<Obj2>>,
    pub val: Cell<i64>,
    pub spare: Cell<i64>,
}

pub fn hook2(h: &Hub, o: Rc<Obj2>) {
    h.add(Rc::new(move |x: i64| o.next.as_ref().unwrap().next.as_ref().unwrap().next.as_ref().unwrap().val.set(x)));
}

pub struct S_Obj2 {
    pub next: Option<Box<S_Obj2>>,
    pub val: RefCell<String>,
    pub spare: RefCell<String>,
}

pub fn s_hook2(h: &S_Hub, o: Rc<S_Obj2>) {
    h.add(Rc::new(move |x: String| *o.next.as_ref().unwrap().next.as_ref().unwrap().next.as_ref().unwrap().val.borrow_mut() = x));
}
