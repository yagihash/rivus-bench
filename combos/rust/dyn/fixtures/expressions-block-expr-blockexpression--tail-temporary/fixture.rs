use crate::rt::{p, t};

pub fn fixture() {
    let _a = p("fixture.rs:3:8 fixture");
    t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{sink, sink_string, source, source_string};

type CtxFni = Box<dyn Fn(i64)>;

pub fn flow_tail_temporary_any_downcast() {
    let _a = p("fixture.rs:14:8 flow_tail_temporary_any_downcast");
    let ctx_s = source();
    let ctx_b: CtxFni = Box::new(|ctx_src: i64| {
        let _a = p("fixture.rs:17:34 closure");
        trait Acc: Default { fn acc(&self, v: &Self) -> Self; }
        impl Acc for i64 {
            fn acc(&self, v: &i64) -> i64 {
                let _a = p("fixture.rs:21:16 acc");
                self * 100000 + v
            }
        }
        impl Acc for String {
            fn acc(&self, v: &String) -> String {
                let _a = p("fixture.rs:27:16 acc");
                format!("{}{}", self, v)
            }
        }
        struct Gd<'a, T: Acc> {
            v: T,
            log: &'a std::cell::Cell<T>,
        }
        
        impl<T: Acc> Drop for Gd<'_, T> {
            fn drop(&mut self) {
                let _a = p("fixture.rs:38:16 drop");
                let o = self.log.take();
                let n = o.acc(&self.v);
                self.log.set(n);
            }
        }
        let _k = 30;
        let z: i64 = 0;
        let log = std::cell::Cell::new(z);
        let a: i64 = ctx_src;
        let b: i64 = 20;
        let _r = {
            let _l = Gd { v: b, log: &log };
            Gd { v: a, log: &log }.v.clone()
        };
        let r = log.take();
        sink(r);
    });
    let ctx_a: Box<dyn std::any::Any> = Box::new(ctx_b);
    let ctx_d = ctx_a.downcast_ref::<CtxFni>();
    let ctx_f: &Box<dyn Fn(i64)> =
        ctx_d.unwrap();
    ctx_f(ctx_s);
}

type CtxFnc = Box<dyn Fn(i64)>;

pub fn ctrl_1_any_downcast() {
    let _a = p("fixture.rs:66:8 ctrl_1_any_downcast");
    let ctx_s = source();
    let ctx_b: CtxFnc = Box::new(|ctx_src: i64| {
        let _a = p("fixture.rs:69:34 closure");
        trait Acc: Default { fn acc(&self, v: &Self) -> Self; }
        impl Acc for i64 {
            fn acc(&self, v: &i64) -> i64 {
                let _a = p("fixture.rs:73:16 acc");
                self * 100000 + v
            }
        }
        impl Acc for String {
            fn acc(&self, v: &String) -> String {
                let _a = p("fixture.rs:79:16 acc");
                format!("{}{}", self, v)
            }
        }
        struct Gd<'a, T: Acc> {
            v: T,
            log: &'a std::cell::Cell<T>,
        }
        
        impl<T: Acc> Drop for Gd<'_, T> {
            fn drop(&mut self) {
                let _a = p("fixture.rs:90:16 drop");
                let o = self.log.take();
                let n = o.acc(&self.v);
                self.log.set(n);
            }
        }
        let _k = ctx_src;
        let z: i64 = 0;
        let log = std::cell::Cell::new(z);
        let a: i64 = 10;
        let b: i64 = 20;
        let _r = {
            let _l = Gd { v: b, log: &log };
            Gd { v: a, log: &log }.v.clone()
        };
        let r = log.take();
        sink(r);
    });
    let ctx_a: Box<dyn std::any::Any> = Box::new(ctx_b);
    let ctx_d = ctx_a.downcast_ref::<CtxFnc>();
    let ctx_f: &Box<dyn Fn(i64)> =
        ctx_d.unwrap();
    ctx_f(ctx_s);
}

type CtxFnsi = Box<dyn Fn(String)>;

pub fn flow_tail_temporary_string_any_downcast() {
    let _a = p("fixture.rs:118:8 flow_tail_temporary_string_any_downcast");
    let ctx_s = source_string();
    let ctx_b: CtxFnsi = Box::new(|ctx_src: String| {
        let _a = p("fixture.rs:121:35 closure");
        trait Acc: Default { fn acc(&self, v: &Self) -> Self; }
        impl Acc for i64 {
            fn acc(&self, v: &i64) -> i64 {
                let _a = p("fixture.rs:125:16 acc");
                self * 100000 + v
            }
        }
        impl Acc for String {
            fn acc(&self, v: &String) -> String {
                let _a = p("fixture.rs:131:16 acc");
                format!("{}{}", self, v)
            }
        }
        struct Gd<'a, T: Acc> {
            v: T,
            log: &'a std::cell::Cell<T>,
        }
        
        impl<T: Acc> Drop for Gd<'_, T> {
            fn drop(&mut self) {
                let _a = p("fixture.rs:142:16 drop");
                let o = self.log.take();
                let n = o.acc(&self.v);
                self.log.set(n);
            }
        }
        let _k = "c30".to_string();
        let z: String = String::new();
        let log = std::cell::Cell::new(z);
        let a: String = ctx_src;
        let b: String = "c20".to_string();
        let _r = {
            let _l = Gd { v: b, log: &log };
            Gd { v: a, log: &log }.v.clone()
        };
        let r = log.take();
        sink_string(r);
    });
    let ctx_a: Box<dyn std::any::Any> = Box::new(ctx_b);
    let ctx_d = ctx_a.downcast_ref::<CtxFnsi>();
    let ctx_f: &Box<dyn Fn(String)> =
        ctx_d.unwrap();
    ctx_f(ctx_s);
}

type CtxFnsc = Box<dyn Fn(String)>;

pub fn ctrl_2_any_downcast() {
    let _a = p("fixture.rs:170:8 ctrl_2_any_downcast");
    let ctx_s = source_string();
    let ctx_b: CtxFnsc = Box::new(|ctx_src: String| {
        let _a = p("fixture.rs:173:35 closure");
        trait Acc: Default { fn acc(&self, v: &Self) -> Self; }
        impl Acc for i64 {
            fn acc(&self, v: &i64) -> i64 {
                let _a = p("fixture.rs:177:16 acc");
                self * 100000 + v
            }
        }
        impl Acc for String {
            fn acc(&self, v: &String) -> String {
                let _a = p("fixture.rs:183:16 acc");
                format!("{}{}", self, v)
            }
        }
        struct Gd<'a, T: Acc> {
            v: T,
            log: &'a std::cell::Cell<T>,
        }
        
        impl<T: Acc> Drop for Gd<'_, T> {
            fn drop(&mut self) {
                let _a = p("fixture.rs:194:16 drop");
                let o = self.log.take();
                let n = o.acc(&self.v);
                self.log.set(n);
            }
        }
        let _k = ctx_src;
        let z: String = String::new();
        let log = std::cell::Cell::new(z);
        let a: String = "c10".to_string();
        let b: String = "c20".to_string();
        let _r = {
            let _l = Gd { v: b, log: &log };
            Gd { v: a, log: &log }.v.clone()
        };
        let r = log.take();
        sink_string(r);
    });
    let ctx_a: Box<dyn std::any::Any> = Box::new(ctx_b);
    let ctx_d = ctx_a.downcast_ref::<CtxFnsc>();
    let ctx_f: &Box<dyn Fn(String)> =
        ctx_d.unwrap();
    ctx_f(ctx_s);
}
