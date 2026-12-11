use crate::rt::{p, t};

pub fn fixture() {
    let _a = p("fixture.rs:3:8 fixture");
    t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{sink, source};

type CtxFne = Box<dyn Fn(i64) -> i64>;

pub fn flow_read_any_downcast() {
    let _a = p("fixture.rs:14:8 flow_read_any_downcast");
    let ctx_s = source();
    let ctx_b: CtxFne = Box::new(|ctx_src: i64| -> i64 {
        let _a = p("fixture.rs:17:34 closure");
        struct OvS<T> {
            f: T,
            g: T,
        }
        
        struct OvW<T>(OvS<T>);
        
        impl<T> std::ops::Deref for OvW<T> {
            type Target = OvS<T>;
            fn deref(&self) -> &OvS<T> {
                let _a = p("fixture.rs:28:16 deref");
                &self.0
            }
        }
        let a = ctx_src;
        let b = 20;
        let s = OvS { f: a, g: b };
        let w = OvW(s);
        let r = w.f.clone();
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
        let _a = p("fixture.rs:51:8 CtxObjE::run");
        struct OvS<T> {
            f: T,
            g: T,
        }
        
        struct OvW<T>(OvS<T>);
        
        impl<T> std::ops::Deref for OvW<T> {
            type Target = OvS<T>;
            fn deref(&self) -> &OvS<T> {
                let _a = p("fixture.rs:62:16 deref");
                &self.0
            }
        }
        let a = ctx_src;
        let b = 20;
        let s = OvS { f: a, g: b };
        let w = OvW(s);
        let r = w.f.clone();
        r
    }
}

pub fn flow_read_any_method() {
    let _a = p("fixture.rs:76:8 flow_read_any_method");
    let ctx_s = source();
    let ctx_a: Box<dyn std::any::Any> = Box::new(CtxObjE);
    let ctx_d = ctx_a.downcast::<CtxObjE>();
    let ctx_o = ctx_d.unwrap();
    let ctx_r = ctx_o.run(ctx_s);
    sink(ctx_r);
}

type CtxFnc = Box<dyn Fn(i64) -> i64>;

pub fn ctrl_1_any_downcast() {
    let _a = p("fixture.rs:88:8 ctrl_1_any_downcast");
    let ctx_s = source();
    let ctx_b: CtxFnc = Box::new(|ctx_src: i64| -> i64 {
        let _a = p("fixture.rs:91:34 closure");
        struct OvS<T> {
            f: T,
            g: T,
        }
        
        struct OvW<T>(OvS<T>);
        
        impl<T> std::ops::Deref for OvW<T> {
            type Target = OvS<T>;
            fn deref(&self) -> &OvS<T> {
                let _a = p("fixture.rs:102:16 deref");
                &self.0
            }
        }
        let a = 10;
        let b = ctx_src;
        let s = OvS { f: a, g: b };
        let w = OvW(s);
        let r = w.f.clone();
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
        let _a = p("fixture.rs:125:8 CtxObjC::run");
        struct OvS<T> {
            f: T,
            g: T,
        }
        
        struct OvW<T>(OvS<T>);
        
        impl<T> std::ops::Deref for OvW<T> {
            type Target = OvS<T>;
            fn deref(&self) -> &OvS<T> {
                let _a = p("fixture.rs:136:16 deref");
                &self.0
            }
        }
        let a = 10;
        let b = ctx_src;
        let s = OvS { f: a, g: b };
        let w = OvW(s);
        let r = w.f.clone();
        r
    }
}

pub fn ctrl_1_any_method() {
    let _a = p("fixture.rs:150:8 ctrl_1_any_method");
    let ctx_s = source();
    let ctx_a: Box<dyn std::any::Any> = Box::new(CtxObjC);
    let ctx_d = ctx_a.downcast::<CtxObjC>();
    let ctx_o = ctx_d.unwrap();
    let ctx_r = ctx_o.run(ctx_s);
    sink(ctx_r);
}
