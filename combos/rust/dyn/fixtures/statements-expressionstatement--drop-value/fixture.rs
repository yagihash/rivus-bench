use crate::rt::{p, t};

pub fn fixture() {
    let _a = p("fixture.rs:3:8 fixture");
    t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{sink, sink_string, source, source_string};

type CtxFni = Box<dyn Fn(i64)>;

pub fn flow_drop_value_any_downcast() {
    let _a = p("fixture.rs:14:8 flow_drop_value_any_downcast");
    let ctx_s = source();
    let ctx_b: CtxFni = Box::new(|ctx_src: i64| {
        let _a = p("fixture.rs:17:34 closure");
        struct Gd<'a, T: Clone> {
            v: T,
            log: &'a std::cell::RefCell<Vec<T>>,
        }
        
        impl<T: Clone> Drop for Gd<'_, T> {
            fn drop(&mut self) {
                let _a = p("fixture.rs:25:16 drop");
                let v = self.v.clone();
                let mut l = self.log.borrow_mut();
                l.push(v);
            }
        }
        let a: i64 = ctx_src;
        let b: i64 = 20;
        let v: Vec<i64> = Vec::new();
        let log = std::cell::RefCell::new(v);
        Gd { v: a, log: &log };
        let g = Gd { v: b, log: &log };
        let first = {
            let l = log.borrow();
            l[0].clone()
        };
        sink(first);
        let _ = &g;
    });
    let ctx_a: Box<dyn std::any::Any> = Box::new(ctx_b);
    let ctx_d = ctx_a.downcast_ref::<CtxFni>();
    let ctx_f: &Box<dyn Fn(i64)> =
        ctx_d.unwrap();
    ctx_f(ctx_s);
}

type CtxFnc = Box<dyn Fn(i64)>;

pub fn ctrl_1_any_downcast() {
    let _a = p("fixture.rs:54:8 ctrl_1_any_downcast");
    let ctx_s = source();
    let ctx_b: CtxFnc = Box::new(|ctx_src: i64| {
        let _a = p("fixture.rs:57:34 closure");
        struct Gd<'a, T: Clone> {
            v: T,
            log: &'a std::cell::RefCell<Vec<T>>,
        }
        
        impl<T: Clone> Drop for Gd<'_, T> {
            fn drop(&mut self) {
                let _a = p("fixture.rs:65:16 drop");
                let v = self.v.clone();
                let mut l = self.log.borrow_mut();
                l.push(v);
            }
        }
        let a: i64 = 10;
        let b: i64 = ctx_src;
        let v: Vec<i64> = Vec::new();
        let log = std::cell::RefCell::new(v);
        Gd { v: a, log: &log };
        let g = Gd { v: b, log: &log };
        let first = {
            let l = log.borrow();
            l[0].clone()
        };
        sink(first);
        let _ = &g;
    });
    let ctx_a: Box<dyn std::any::Any> = Box::new(ctx_b);
    let ctx_d = ctx_a.downcast_ref::<CtxFnc>();
    let ctx_f: &Box<dyn Fn(i64)> =
        ctx_d.unwrap();
    ctx_f(ctx_s);
}

type CtxFnsi = Box<dyn Fn(String)>;

pub fn flow_drop_value_string_any_downcast() {
    let _a = p("fixture.rs:94:8 flow_drop_value_string_any_downcast");
    let ctx_s = source_string();
    let ctx_b: CtxFnsi = Box::new(|ctx_src: String| {
        let _a = p("fixture.rs:97:35 closure");
        struct Gd<'a, T: Clone> {
            v: T,
            log: &'a std::cell::RefCell<Vec<T>>,
        }
        
        impl<T: Clone> Drop for Gd<'_, T> {
            fn drop(&mut self) {
                let _a = p("fixture.rs:105:16 drop");
                let v = self.v.clone();
                let mut l = self.log.borrow_mut();
                l.push(v);
            }
        }
        let a: String = ctx_src;
        let b: String = "c20".to_string();
        let v: Vec<String> = Vec::new();
        let log = std::cell::RefCell::new(v);
        Gd { v: a, log: &log };
        let g = Gd { v: b, log: &log };
        let first = {
            let l = log.borrow();
            l[0].clone()
        };
        sink_string(first);
        let _ = &g;
    });
    let ctx_a: Box<dyn std::any::Any> = Box::new(ctx_b);
    let ctx_d = ctx_a.downcast_ref::<CtxFnsi>();
    let ctx_f: &Box<dyn Fn(String)> =
        ctx_d.unwrap();
    ctx_f(ctx_s);
}

type CtxFnsc = Box<dyn Fn(String)>;

pub fn ctrl_2_any_downcast() {
    let _a = p("fixture.rs:134:8 ctrl_2_any_downcast");
    let ctx_s = source_string();
    let ctx_b: CtxFnsc = Box::new(|ctx_src: String| {
        let _a = p("fixture.rs:137:35 closure");
        struct Gd<'a, T: Clone> {
            v: T,
            log: &'a std::cell::RefCell<Vec<T>>,
        }
        
        impl<T: Clone> Drop for Gd<'_, T> {
            fn drop(&mut self) {
                let _a = p("fixture.rs:145:16 drop");
                let v = self.v.clone();
                let mut l = self.log.borrow_mut();
                l.push(v);
            }
        }
        let a: String = "c10".to_string();
        let b: String = ctx_src;
        let v: Vec<String> = Vec::new();
        let log = std::cell::RefCell::new(v);
        Gd { v: a, log: &log };
        let g = Gd { v: b, log: &log };
        let first = {
            let l = log.borrow();
            l[0].clone()
        };
        sink_string(first);
        let _ = &g;
    });
    let ctx_a: Box<dyn std::any::Any> = Box::new(ctx_b);
    let ctx_d = ctx_a.downcast_ref::<CtxFnsc>();
    let ctx_f: &Box<dyn Fn(String)> =
        ctx_d.unwrap();
    ctx_f(ctx_s);
}
