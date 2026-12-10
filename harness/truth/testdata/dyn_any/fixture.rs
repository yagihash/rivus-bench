use crate::rt::{p, t};

use std::any::Any;

struct S;

impl S {
    fn m(&self, n: i32) -> i32 {
        let _a = p("fixture.rs:8:8 m");
        n
    }
}

pub fn fixture() {
    let _a = p("fixture.rs:14:8 fixture");
    t(1);
    let b: Box<dyn Any> = Box::new(Box::new(|n: i32| -> i32 {
        let _a = p("fixture.rs:17:50 closure");
        n
    }) as Box<dyn Fn(i32) -> i32>);
    let f: &Box<dyn Fn(i32) -> i32> = b.downcast_ref::<Box<dyn Fn(i32) -> i32>>().unwrap();
    f(1);
    let c: Box<dyn Any> = Box::new(S);
    c.downcast_ref::<S>().unwrap().m(2);
    let d2: Box<dyn Any> = Box::new(S);
    let s = d2.downcast::<S>().unwrap();
    s.m(3);
}
