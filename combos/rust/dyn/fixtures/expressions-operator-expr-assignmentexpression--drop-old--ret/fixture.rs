use crate::rt::{p, t};

pub fn fixture() {
    let _a = p("fixture.rs:3:8 fixture");
    t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{d, sink, source};

type CtxFni = Box<dyn Fn(i64) -> i64>;

pub fn flow_drop_old_any_downcast() {
    let _a = p("fixture.rs:14:8 flow_drop_old_any_downcast");
    let ctx_s = source();
    let ctx_b: CtxFni = Box::new(|ctx_src: i64| -> i64 {
        let _a = p("fixture.rs:17:34 closure");
        struct OvD<'a, T: Clone>(T, &'a std::cell::RefCell<Vec<T>>);
        
        impl<T: Clone> Drop for OvD<'_, T> {
            fn drop(&mut self) {
                let _a = p("fixture.rs:22:16 drop");
                let v = self.0.clone();
                let mut l = self.1.borrow_mut();
                l.push(v);
            }
        }
        let a: i64 = ctx_src;
        let b: i64 = 20;
        let _k = 30;
        let v: Vec<i64> = Vec::new();
        let log = std::cell::RefCell::new(v);
        {
            let mut x = OvD(a, &log);
            let _ = &x;
            x = OvD(b, &log);
            let _ = &x;
        }
        let l = log.borrow();
        let first = l[0].clone();
        let second = l[1].clone();
        if crate::rt::d() { first } else { second }
    });
    let ctx_a: Box<dyn std::any::Any> = Box::new(ctx_b);
    let ctx_d = ctx_a.downcast_ref::<CtxFni>();
    let ctx_f: &Box<dyn Fn(i64) -> i64> =
        ctx_d.unwrap();
    let ctx_r = ctx_f(ctx_s);
    sink(ctx_r);
}

type CtxFnc = Box<dyn Fn(i64) -> i64>;

pub fn ctrl_1_any_downcast() {
    let _a = p("fixture.rs:55:8 ctrl_1_any_downcast");
    let ctx_s = source();
    let ctx_b: CtxFnc = Box::new(|ctx_src: i64| -> i64 {
        let _a = p("fixture.rs:58:34 closure");
        struct OvD<'a, T: Clone>(T, &'a std::cell::RefCell<Vec<T>>);
        
        impl<T: Clone> Drop for OvD<'_, T> {
            fn drop(&mut self) {
                let _a = p("fixture.rs:63:16 drop");
                let v = self.0.clone();
                let mut l = self.1.borrow_mut();
                l.push(v);
            }
        }
        let a: i64 = 10;
        let b: i64 = 20;
        let _k = ctx_src;
        let v: Vec<i64> = Vec::new();
        let log = std::cell::RefCell::new(v);
        {
            let mut x = OvD(a, &log);
            let _ = &x;
            x = OvD(b, &log);
            let _ = &x;
        }
        let l = log.borrow();
        let first = l[0].clone();
        let second = l[1].clone();
        if crate::rt::d() { first } else { second }
    });
    let ctx_a: Box<dyn std::any::Any> = Box::new(ctx_b);
    let ctx_d = ctx_a.downcast_ref::<CtxFnc>();
    let ctx_f: &Box<dyn Fn(i64) -> i64> =
        ctx_d.unwrap();
    let ctx_r = ctx_f(ctx_s);
    sink(ctx_r);
}
