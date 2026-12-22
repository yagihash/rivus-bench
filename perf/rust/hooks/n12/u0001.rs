use std::cell::{Cell, RefCell};
use std::rc::Rc;
use crate::hub::{Hub, S_Hub};

pub struct Obj5 {
    pub next: Option<Box<Obj5>>,
    pub val: Cell<i64>,
    pub spare: Cell<i64>,
}

pub fn hook5(h: &Hub, o: Rc<Obj5>) {
    h.add(Rc::new(move |x: i64| o.next.as_ref().unwrap().next.as_ref().unwrap().next.as_ref().unwrap().val.set(x)));
}

pub struct S_Obj5 {
    pub next: Option<Box<S_Obj5>>,
    pub val: RefCell<String>,
    pub spare: RefCell<String>,
}

pub fn s_hook5(h: &S_Hub, o: Rc<S_Obj5>) {
    h.add(Rc::new(move |x: String| *o.next.as_ref().unwrap().next.as_ref().unwrap().next.as_ref().unwrap().val.borrow_mut() = x));
}

pub struct Obj6 {
    pub next: Option<Box<Obj6>>,
    pub val: Cell<i64>,
    pub spare: Cell<i64>,
}

pub fn hook6(h: &Hub, o: Rc<Obj6>) {
    h.add(Rc::new(move |x: i64| o.next.as_ref().unwrap().next.as_ref().unwrap().next.as_ref().unwrap().val.set(x)));
}

pub struct S_Obj6 {
    pub next: Option<Box<S_Obj6>>,
    pub val: RefCell<String>,
    pub spare: RefCell<String>,
}

pub fn s_hook6(h: &S_Hub, o: Rc<S_Obj6>) {
    h.add(Rc::new(move |x: String| *o.next.as_ref().unwrap().next.as_ref().unwrap().next.as_ref().unwrap().val.borrow_mut() = x));
}

pub struct Obj7 {
    pub next: Option<Box<Obj7>>,
    pub val: Cell<i64>,
    pub spare: Cell<i64>,
}

pub fn hook7(h: &Hub, o: Rc<Obj7>) {
    h.add(Rc::new(move |x: i64| o.next.as_ref().unwrap().next.as_ref().unwrap().next.as_ref().unwrap().val.set(x)));
}

pub struct S_Obj7 {
    pub next: Option<Box<S_Obj7>>,
    pub val: RefCell<String>,
    pub spare: RefCell<String>,
}

pub fn s_hook7(h: &S_Hub, o: Rc<S_Obj7>) {
    h.add(Rc::new(move |x: String| *o.next.as_ref().unwrap().next.as_ref().unwrap().next.as_ref().unwrap().val.borrow_mut() = x));
}

pub struct Obj8 {
    pub next: Option<Box<Obj8>>,
    pub val: Cell<i64>,
    pub spare: Cell<i64>,
}

pub fn hook8(h: &Hub, o: Rc<Obj8>) {
    h.add(Rc::new(move |x: i64| o.next.as_ref().unwrap().next.as_ref().unwrap().next.as_ref().unwrap().val.set(x)));
}

pub struct S_Obj8 {
    pub next: Option<Box<S_Obj8>>,
    pub val: RefCell<String>,
    pub spare: RefCell<String>,
}

pub fn s_hook8(h: &S_Hub, o: Rc<S_Obj8>) {
    h.add(Rc::new(move |x: String| *o.next.as_ref().unwrap().next.as_ref().unwrap().next.as_ref().unwrap().val.borrow_mut() = x));
}

pub struct Obj9 {
    pub next: Option<Box<Obj9>>,
    pub val: Cell<i64>,
    pub spare: Cell<i64>,
}

pub fn hook9(h: &Hub, o: Rc<Obj9>) {
    h.add(Rc::new(move |x: i64| o.next.as_ref().unwrap().next.as_ref().unwrap().next.as_ref().unwrap().val.set(x)));
}

pub struct S_Obj9 {
    pub next: Option<Box<S_Obj9>>,
    pub val: RefCell<String>,
    pub spare: RefCell<String>,
}

pub fn s_hook9(h: &S_Hub, o: Rc<S_Obj9>) {
    h.add(Rc::new(move |x: String| *o.next.as_ref().unwrap().next.as_ref().unwrap().next.as_ref().unwrap().val.borrow_mut() = x));
}
