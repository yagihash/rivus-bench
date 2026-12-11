use crate::rt::{p, t};

pub fn fixture() {
    let _a = p("fixture.rs:3:8 fixture");
    t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{sink, sink_string, source, source_string};

type CtxFni = Box<dyn Fn(i64)>;

pub fn flow_moved_into_call_any_downcast() {
    let _a = p("fixture.rs:14:8 flow_moved_into_call_any_downcast");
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
        
        fn fl_consume<T: Acc>(_v: Gd<'_, T>) {
            let _a = p("fixture.rs:46:12 fl_consume");
        }
        let z: i64 = 0;
        let log = std::cell::Cell::new(z);
        let a = Gd { v: ctx_src, log: &log };
        let b = Gd { v: 20, log: &log };
        let c = Gd { v: 30, log: &log };
        fl_consume(a);
        std::mem::drop(b);
        let r = log.take();
        sink(r);
        let _ = &c;
    });
    let ctx_a: Box<dyn std::any::Any> = Box::new(ctx_b);
    let ctx_d = ctx_a.downcast_ref::<CtxFni>();
    let ctx_f: &Box<dyn Fn(i64)> =
        ctx_d.unwrap();
    ctx_f(ctx_s);
}

type CtxFnc = Box<dyn Fn(i64)>;

pub fn ctrl_1_any_downcast() {
    let _a = p("fixture.rs:69:8 ctrl_1_any_downcast");
    let ctx_s = source();
    let ctx_b: CtxFnc = Box::new(|ctx_src: i64| {
        let _a = p("fixture.rs:72:34 closure");
        trait Acc: Default { fn acc(&self, v: &Self) -> Self; }
        impl Acc for i64 {
            fn acc(&self, v: &i64) -> i64 {
                let _a = p("fixture.rs:76:16 acc");
                self * 100000 + v
            }
        }
        impl Acc for String {
            fn acc(&self, v: &String) -> String {
                let _a = p("fixture.rs:82:16 acc");
                format!("{}{}", self, v)
            }
        }
        struct Gd<'a, T: Acc> {
            v: T,
            log: &'a std::cell::Cell<T>,
        }
        
        impl<T: Acc> Drop for Gd<'_, T> {
            fn drop(&mut self) {
                let _a = p("fixture.rs:93:16 drop");
                let o = self.log.take();
                let n = o.acc(&self.v);
                self.log.set(n);
            }
        }
        
        fn fl_consume<T: Acc>(_v: Gd<'_, T>) {
            let _a = p("fixture.rs:101:12 fl_consume");
        }
        let z: i64 = 0;
        let log = std::cell::Cell::new(z);
        let a = Gd { v: 10, log: &log };
        let b = Gd { v: 20, log: &log };
        let c = Gd { v: ctx_src, log: &log };
        fl_consume(a);
        std::mem::drop(b);
        let r = log.take();
        sink(r);
        let _ = &c;
    });
    let ctx_a: Box<dyn std::any::Any> = Box::new(ctx_b);
    let ctx_d = ctx_a.downcast_ref::<CtxFnc>();
    let ctx_f: &Box<dyn Fn(i64)> =
        ctx_d.unwrap();
    ctx_f(ctx_s);
}

type CtxFnsi = Box<dyn Fn(String)>;

pub fn flow_moved_into_call_string_any_downcast() {
    let _a = p("fixture.rs:124:8 flow_moved_into_call_string_any_downcast");
    let ctx_s = source_string();
    let ctx_b: CtxFnsi = Box::new(|ctx_src: String| {
        let _a = p("fixture.rs:127:35 closure");
        trait Acc: Default { fn acc(&self, v: &Self) -> Self; }
        impl Acc for i64 {
            fn acc(&self, v: &i64) -> i64 {
                let _a = p("fixture.rs:131:16 acc");
                self * 100000 + v
            }
        }
        impl Acc for String {
            fn acc(&self, v: &String) -> String {
                let _a = p("fixture.rs:137:16 acc");
                format!("{}{}", self, v)
            }
        }
        struct Gd<'a, T: Acc> {
            v: T,
            log: &'a std::cell::Cell<T>,
        }
        
        impl<T: Acc> Drop for Gd<'_, T> {
            fn drop(&mut self) {
                let _a = p("fixture.rs:148:16 drop");
                let o = self.log.take();
                let n = o.acc(&self.v);
                self.log.set(n);
            }
        }
        
        fn fl_consume<T: Acc>(_v: Gd<'_, T>) {
            let _a = p("fixture.rs:156:12 fl_consume");
        }
        let z: String = String::new();
        let log = std::cell::Cell::new(z);
        let a = Gd { v: ctx_src, log: &log };
        let b = Gd { v: "c20".to_string(), log: &log };
        let c = Gd { v: "c30".to_string(), log: &log };
        fl_consume(a);
        std::mem::drop(b);
        let r = log.take();
        sink_string(r);
        let _ = &c;
    });
    let ctx_a: Box<dyn std::any::Any> = Box::new(ctx_b);
    let ctx_d = ctx_a.downcast_ref::<CtxFnsi>();
    let ctx_f: &Box<dyn Fn(String)> =
        ctx_d.unwrap();
    ctx_f(ctx_s);
}

type CtxFnsc = Box<dyn Fn(String)>;

pub fn ctrl_2_any_downcast() {
    let _a = p("fixture.rs:179:8 ctrl_2_any_downcast");
    let ctx_s = source_string();
    let ctx_b: CtxFnsc = Box::new(|ctx_src: String| {
        let _a = p("fixture.rs:182:35 closure");
        trait Acc: Default { fn acc(&self, v: &Self) -> Self; }
        impl Acc for i64 {
            fn acc(&self, v: &i64) -> i64 {
                let _a = p("fixture.rs:186:16 acc");
                self * 100000 + v
            }
        }
        impl Acc for String {
            fn acc(&self, v: &String) -> String {
                let _a = p("fixture.rs:192:16 acc");
                format!("{}{}", self, v)
            }
        }
        struct Gd<'a, T: Acc> {
            v: T,
            log: &'a std::cell::Cell<T>,
        }
        
        impl<T: Acc> Drop for Gd<'_, T> {
            fn drop(&mut self) {
                let _a = p("fixture.rs:203:16 drop");
                let o = self.log.take();
                let n = o.acc(&self.v);
                self.log.set(n);
            }
        }
        
        fn fl_consume<T: Acc>(_v: Gd<'_, T>) {
            let _a = p("fixture.rs:211:12 fl_consume");
        }
        let z: String = String::new();
        let log = std::cell::Cell::new(z);
        let a = Gd { v: "c10".to_string(), log: &log };
        let b = Gd { v: "c20".to_string(), log: &log };
        let c = Gd { v: ctx_src, log: &log };
        fl_consume(a);
        std::mem::drop(b);
        let r = log.take();
        sink_string(r);
        let _ = &c;
    });
    let ctx_a: Box<dyn std::any::Any> = Box::new(ctx_b);
    let ctx_d = ctx_a.downcast_ref::<CtxFnsc>();
    let ctx_f: &Box<dyn Fn(String)> =
        ctx_d.unwrap();
    ctx_f(ctx_s);
}
