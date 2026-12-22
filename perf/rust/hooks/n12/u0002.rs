use std::cell::{Cell, RefCell};
use std::rc::Rc;
use crate::hub::{Hub, S_Hub};

pub struct Obj10 {
    pub next: Option<Box<Obj10>>,
    pub val: Cell<i64>,
    pub spare: Cell<i64>,
}

pub fn hook10(h: &Hub, o: Rc<Obj10>) {
    h.add(Rc::new(move |x: i64| o.next.as_ref().unwrap().next.as_ref().unwrap().next.as_ref().unwrap().val.set(x)));
}

pub struct S_Obj10 {
    pub next: Option<Box<S_Obj10>>,
    pub val: RefCell<String>,
    pub spare: RefCell<String>,
}

pub fn s_hook10(h: &S_Hub, o: Rc<S_Obj10>) {
    h.add(Rc::new(move |x: String| *o.next.as_ref().unwrap().next.as_ref().unwrap().next.as_ref().unwrap().val.borrow_mut() = x));
}

pub struct Obj11 {
    pub next: Option<Box<Obj11>>,
    pub val: Cell<i64>,
    pub spare: Cell<i64>,
}

pub fn hook11(h: &Hub, o: Rc<Obj11>) {
    h.add(Rc::new(move |x: i64| o.next.as_ref().unwrap().next.as_ref().unwrap().next.as_ref().unwrap().val.set(x)));
}

pub struct S_Obj11 {
    pub next: Option<Box<S_Obj11>>,
    pub val: RefCell<String>,
    pub spare: RefCell<String>,
}

pub fn s_hook11(h: &S_Hub, o: Rc<S_Obj11>) {
    h.add(Rc::new(move |x: String| *o.next.as_ref().unwrap().next.as_ref().unwrap().next.as_ref().unwrap().val.borrow_mut() = x));
}
