use std::any::Any;
use std::cell::{Cell, RefCell};
use std::rc::Rc;
use crate::bench::{sink, sink_string, source, source_string};
use crate::hub::{Hub, S_Hub};
use crate::u0000::*;

pub fn load0(vals: &mut [i64]) {
    vals[0] = source(0);
    vals[1] = source(1);
    vals[2] = source(2);
}

pub fn build0(h: &Hub, objs: &mut Vec<Rc<dyn Any>>) {
    let o0 = Obj0 { next: None, val: Cell::new(0), spare: Cell::new(0) };
    let o0 = Obj0 { next: Some(Box::new(o0)), val: Cell::new(0), spare: Cell::new(0) };
    let o0 = Obj0 { next: Some(Box::new(o0)), val: Cell::new(0), spare: Cell::new(0) };
    let o0 = Obj0 { next: Some(Box::new(o0)), val: Cell::new(0), spare: Cell::new(0) };
    let o0 = Rc::new(o0);
    objs.push(o0.clone());
    hook0(h, o0);
    let o1 = Obj1 { next: None, val: Cell::new(0), spare: Cell::new(0) };
    let o1 = Obj1 { next: Some(Box::new(o1)), val: Cell::new(0), spare: Cell::new(0) };
    let o1 = Obj1 { next: Some(Box::new(o1)), val: Cell::new(0), spare: Cell::new(0) };
    let o1 = Obj1 { next: Some(Box::new(o1)), val: Cell::new(0), spare: Cell::new(0) };
    let o1 = Rc::new(o1);
    objs.push(o1.clone());
    hook1(h, o1);
    let o2 = Obj2 { next: None, val: Cell::new(0), spare: Cell::new(0) };
    let o2 = Obj2 { next: Some(Box::new(o2)), val: Cell::new(0), spare: Cell::new(0) };
    let o2 = Obj2 { next: Some(Box::new(o2)), val: Cell::new(0), spare: Cell::new(0) };
    let o2 = Obj2 { next: Some(Box::new(o2)), val: Cell::new(0), spare: Cell::new(0) };
    let o2 = Rc::new(o2);
    objs.push(o2.clone());
    hook2(h, o2);
}

pub fn check0(objs: &[Rc<dyn Any>]) {
    let o0 = objs[0].downcast_ref::<Obj0>().unwrap();
    sink(0, o0.next.as_ref().unwrap().next.as_ref().unwrap().next.as_ref().unwrap().val.get());
    sink(3, o0.next.as_ref().unwrap().next.as_ref().unwrap().next.as_ref().unwrap().spare.get());
    let o1 = objs[1].downcast_ref::<Obj1>().unwrap();
    sink(1, o1.next.as_ref().unwrap().next.as_ref().unwrap().next.as_ref().unwrap().val.get());
    sink(4, o1.next.as_ref().unwrap().next.as_ref().unwrap().next.as_ref().unwrap().spare.get());
    let o2 = objs[2].downcast_ref::<Obj2>().unwrap();
    sink(2, o2.next.as_ref().unwrap().next.as_ref().unwrap().next.as_ref().unwrap().val.get());
    sink(5, o2.next.as_ref().unwrap().next.as_ref().unwrap().next.as_ref().unwrap().spare.get());
}

pub fn s_load0(vals: &mut [String]) {
    vals[0] = source_string(0);
    vals[1] = source_string(1);
    vals[2] = source_string(2);
}

pub fn s_build0(h: &S_Hub, objs: &mut Vec<Rc<dyn Any>>) {
    let o0 = S_Obj0 { next: None, val: RefCell::new(String::new()), spare: RefCell::new(String::new()) };
    let o0 = S_Obj0 { next: Some(Box::new(o0)), val: RefCell::new(String::new()), spare: RefCell::new(String::new()) };
    let o0 = S_Obj0 { next: Some(Box::new(o0)), val: RefCell::new(String::new()), spare: RefCell::new(String::new()) };
    let o0 = S_Obj0 { next: Some(Box::new(o0)), val: RefCell::new(String::new()), spare: RefCell::new(String::new()) };
    let o0 = Rc::new(o0);
    objs.push(o0.clone());
    s_hook0(h, o0);
    let o1 = S_Obj1 { next: None, val: RefCell::new(String::new()), spare: RefCell::new(String::new()) };
    let o1 = S_Obj1 { next: Some(Box::new(o1)), val: RefCell::new(String::new()), spare: RefCell::new(String::new()) };
    let o1 = S_Obj1 { next: Some(Box::new(o1)), val: RefCell::new(String::new()), spare: RefCell::new(String::new()) };
    let o1 = S_Obj1 { next: Some(Box::new(o1)), val: RefCell::new(String::new()), spare: RefCell::new(String::new()) };
    let o1 = Rc::new(o1);
    objs.push(o1.clone());
    s_hook1(h, o1);
    let o2 = S_Obj2 { next: None, val: RefCell::new(String::new()), spare: RefCell::new(String::new()) };
    let o2 = S_Obj2 { next: Some(Box::new(o2)), val: RefCell::new(String::new()), spare: RefCell::new(String::new()) };
    let o2 = S_Obj2 { next: Some(Box::new(o2)), val: RefCell::new(String::new()), spare: RefCell::new(String::new()) };
    let o2 = S_Obj2 { next: Some(Box::new(o2)), val: RefCell::new(String::new()), spare: RefCell::new(String::new()) };
    let o2 = Rc::new(o2);
    objs.push(o2.clone());
    s_hook2(h, o2);
}

pub fn s_check0(objs: &[Rc<dyn Any>]) {
    let o0 = objs[0].downcast_ref::<S_Obj0>().unwrap();
    sink_string(0, &o0.next.as_ref().unwrap().next.as_ref().unwrap().next.as_ref().unwrap().val.borrow());
    sink_string(3, &o0.next.as_ref().unwrap().next.as_ref().unwrap().next.as_ref().unwrap().spare.borrow());
    let o1 = objs[1].downcast_ref::<S_Obj1>().unwrap();
    sink_string(1, &o1.next.as_ref().unwrap().next.as_ref().unwrap().next.as_ref().unwrap().val.borrow());
    sink_string(4, &o1.next.as_ref().unwrap().next.as_ref().unwrap().next.as_ref().unwrap().spare.borrow());
    let o2 = objs[2].downcast_ref::<S_Obj2>().unwrap();
    sink_string(2, &o2.next.as_ref().unwrap().next.as_ref().unwrap().next.as_ref().unwrap().val.borrow());
    sink_string(5, &o2.next.as_ref().unwrap().next.as_ref().unwrap().next.as_ref().unwrap().spare.borrow());
}
