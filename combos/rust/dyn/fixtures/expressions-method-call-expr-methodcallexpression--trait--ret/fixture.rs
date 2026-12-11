use crate::rt::{p, t};

pub fn fixture() {
    let _a = p("fixture.rs:3:8 fixture");
    t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{d, sink, source};

type CtxFne = Box<dyn Fn(i64) -> i64>;

pub fn flow_receiver_any_downcast() {
    let _a = p("fixture.rs:14:8 flow_receiver_any_downcast");
    let ctx_s = source();
    let ctx_b: CtxFne = Box::new(|ctx_src: i64| -> i64 {
        let _a = p("fixture.rs:17:34 closure");
        trait OvTr<T> {
            fn add(&self, v: T) -> T;
        }
        
        struct OvM<T>(T);
        
        impl<T: Clone> OvTr<T> for OvM<T> {
            fn add(&self, v: T) -> T {
                let _a = p("fixture.rs:26:16 add");
                if crate::rt::d() { self.0.clone() } else { v }
            }
        }
        let _k = 30;
        let a: i64 = ctx_src;
        let b: i64 = 20;
        let m = OvM(a);
        let r = m.add(b);
        r
    });
    let ctx_a: Box<dyn std::any::Any> = Box::new(ctx_b);
    let ctx_d = ctx_a.downcast_ref::<CtxFne>();
    let ctx_f: &Box<dyn Fn(i64) -> i64> =
        ctx_d.unwrap();
    let ctx_r = ctx_f(ctx_s);
    sink(ctx_r);
}

struct CtxObjE;

impl CtxObjE {
    fn run(&self, ctx_src: i64) -> i64 {
        let _a = p("fixture.rs:49:8 CtxObjE::run");
        trait OvTr<T> {
            fn add(&self, v: T) -> T;
        }
        
        struct OvM<T>(T);
        
        impl<T: Clone> OvTr<T> for OvM<T> {
            fn add(&self, v: T) -> T {
                let _a = p("fixture.rs:58:16 add");
                if crate::rt::d() { self.0.clone() } else { v }
            }
        }
        let _k = 30;
        let a: i64 = ctx_src;
        let b: i64 = 20;
        let m = OvM(a);
        let r = m.add(b);
        r
    }
}

pub fn flow_receiver_any_method() {
    let _a = p("fixture.rs:72:8 flow_receiver_any_method");
    let ctx_s = source();
    let ctx_a: Box<dyn std::any::Any> = Box::new(CtxObjE);
    let ctx_d = ctx_a.downcast::<CtxObjE>();
    let ctx_o = ctx_d.unwrap();
    let ctx_r = ctx_o.run(ctx_s);
    sink(ctx_r);
}

type CtxFnc = Box<dyn Fn(i64) -> i64>;

pub fn ctrl_1_any_downcast() {
    let _a = p("fixture.rs:84:8 ctrl_1_any_downcast");
    let ctx_s = source();
    let ctx_b: CtxFnc = Box::new(|ctx_src: i64| -> i64 {
        let _a = p("fixture.rs:87:34 closure");
        trait OvTr<T> {
            fn add(&self, v: T) -> T;
        }
        
        struct OvM<T>(T);
        
        impl<T: Clone> OvTr<T> for OvM<T> {
            fn add(&self, v: T) -> T {
                let _a = p("fixture.rs:96:16 add");
                if crate::rt::d() { self.0.clone() } else { v }
            }
        }
        let _k = ctx_src;
        let a: i64 = 10;
        let b: i64 = 20;
        let m = OvM(a);
        let r = m.add(b);
        r
    });
    let ctx_a: Box<dyn std::any::Any> = Box::new(ctx_b);
    let ctx_d = ctx_a.downcast_ref::<CtxFnc>();
    let ctx_f: &Box<dyn Fn(i64) -> i64> =
        ctx_d.unwrap();
    let ctx_r = ctx_f(ctx_s);
    sink(ctx_r);
}

struct CtxObjC;

impl CtxObjC {
    fn run(&self, ctx_src: i64) -> i64 {
        let _a = p("fixture.rs:119:8 CtxObjC::run");
        trait OvTr<T> {
            fn add(&self, v: T) -> T;
        }
        
        struct OvM<T>(T);
        
        impl<T: Clone> OvTr<T> for OvM<T> {
            fn add(&self, v: T) -> T {
                let _a = p("fixture.rs:128:16 add");
                if crate::rt::d() { self.0.clone() } else { v }
            }
        }
        let _k = ctx_src;
        let a: i64 = 10;
        let b: i64 = 20;
        let m = OvM(a);
        let r = m.add(b);
        r
    }
}

pub fn ctrl_1_any_method() {
    let _a = p("fixture.rs:142:8 ctrl_1_any_method");
    let ctx_s = source();
    let ctx_a: Box<dyn std::any::Any> = Box::new(CtxObjC);
    let ctx_d = ctx_a.downcast::<CtxObjC>();
    let ctx_o = ctx_d.unwrap();
    let ctx_r = ctx_o.run(ctx_s);
    sink(ctx_r);
}
