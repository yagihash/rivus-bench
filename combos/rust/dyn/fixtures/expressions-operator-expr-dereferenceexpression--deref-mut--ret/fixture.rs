use crate::rt::{p, t};

pub fn fixture() {
    let _a = p("fixture.rs:3:8 fixture");
    t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{d, sink, source};

type CtxFne = Box<dyn Fn(i64) -> i64>;

pub fn flow_read_any_downcast() {
    let _a = p("fixture.rs:14:8 flow_read_any_downcast");
    let ctx_s = source();
    let ctx_b: CtxFne = Box::new(|ctx_src: i64| -> i64 {
        let _a = p("fixture.rs:17:34 closure");
        struct OvR<T>(T);
        
        impl<T> std::ops::Deref for OvR<T> {
            type Target = T;
            fn deref(&self) -> &T {
                let _a = p("fixture.rs:23:16 deref");
                &self.0
            }
        }
        
        impl<T> std::ops::DerefMut for OvR<T> {
            fn deref_mut(&mut self) -> &mut T {
                let _a = p("fixture.rs:30:16 deref_mut");
                &mut self.0
            }
        }
        let a: i64 = ctx_src;
        let _k = 30;
        let mut w = OvR(a);
        let seen = (*w).clone();
        *w = 20;
        if crate::rt::d() { seen } else { w.0 }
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
        let _a = p("fixture.rs:53:8 CtxObjE::run");
        struct OvR<T>(T);
        
        impl<T> std::ops::Deref for OvR<T> {
            type Target = T;
            fn deref(&self) -> &T {
                let _a = p("fixture.rs:59:16 deref");
                &self.0
            }
        }
        
        impl<T> std::ops::DerefMut for OvR<T> {
            fn deref_mut(&mut self) -> &mut T {
                let _a = p("fixture.rs:66:16 deref_mut");
                &mut self.0
            }
        }
        let a: i64 = ctx_src;
        let _k = 30;
        let mut w = OvR(a);
        let seen = (*w).clone();
        *w = 20;
        if crate::rt::d() { seen } else { w.0 }
    }
}

pub fn flow_read_any_method() {
    let _a = p("fixture.rs:80:8 flow_read_any_method");
    let ctx_s = source();
    let ctx_a: Box<dyn std::any::Any> = Box::new(CtxObjE);
    let ctx_d = ctx_a.downcast::<CtxObjE>();
    let ctx_o = ctx_d.unwrap();
    let ctx_r = ctx_o.run(ctx_s);
    sink(ctx_r);
}

type CtxFnc = Box<dyn Fn(i64) -> i64>;

pub fn ctrl_1_any_downcast() {
    let _a = p("fixture.rs:92:8 ctrl_1_any_downcast");
    let ctx_s = source();
    let ctx_b: CtxFnc = Box::new(|ctx_src: i64| -> i64 {
        let _a = p("fixture.rs:95:34 closure");
        struct OvR<T>(T);
        
        impl<T> std::ops::Deref for OvR<T> {
            type Target = T;
            fn deref(&self) -> &T {
                let _a = p("fixture.rs:101:16 deref");
                &self.0
            }
        }
        
        impl<T> std::ops::DerefMut for OvR<T> {
            fn deref_mut(&mut self) -> &mut T {
                let _a = p("fixture.rs:108:16 deref_mut");
                &mut self.0
            }
        }
        let a: i64 = 10;
        let _k = ctx_src;
        let mut w = OvR(a);
        let seen = (*w).clone();
        *w = 20;
        if crate::rt::d() { seen } else { w.0 }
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
        let _a = p("fixture.rs:131:8 CtxObjC::run");
        struct OvR<T>(T);
        
        impl<T> std::ops::Deref for OvR<T> {
            type Target = T;
            fn deref(&self) -> &T {
                let _a = p("fixture.rs:137:16 deref");
                &self.0
            }
        }
        
        impl<T> std::ops::DerefMut for OvR<T> {
            fn deref_mut(&mut self) -> &mut T {
                let _a = p("fixture.rs:144:16 deref_mut");
                &mut self.0
            }
        }
        let a: i64 = 10;
        let _k = ctx_src;
        let mut w = OvR(a);
        let seen = (*w).clone();
        *w = 20;
        if crate::rt::d() { seen } else { w.0 }
    }
}

pub fn ctrl_1_any_method() {
    let _a = p("fixture.rs:158:8 ctrl_1_any_method");
    let ctx_s = source();
    let ctx_a: Box<dyn std::any::Any> = Box::new(CtxObjC);
    let ctx_d = ctx_a.downcast::<CtxObjC>();
    let ctx_o = ctx_d.unwrap();
    let ctx_r = ctx_o.run(ctx_s);
    sink(ctx_r);
}
