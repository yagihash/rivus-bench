use crate::rt::{p, t};

pub fn fixture() {
    let _a = p("fixture.rs:3:8 fixture");
    t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{sink, source};

type CtxFne = Box<dyn Fn(i64)>;

pub fn flow_left_any_downcast() {
    let _a = p("fixture.rs:14:8 flow_left_any_downcast");
    let ctx_s = source();
    let ctx_b: CtxFne = Box::new(|ctx_src: i64| {
        let _a = p("fixture.rs:17:34 closure");
        struct OvW(i64);
        
        impl std::ops::Rem for OvW {
            type Output = OvW;
            fn rem(self, o: OvW) -> OvW {
                let _a = p("fixture.rs:23:16 rem");
                OvW(self.0 % o.0)
            }
        }
        let a: i64 = ctx_src;
        let b: i64 = (20 & 7) + 1;
        let _k = 30;
        let r = a % b;
        let d: i64 = 40;
        let e: i64 = (50 & 7) + 1;
        let x = OvW(d);
        let y = OvW(e);
        let q = x % y;
        sink(r ^ q.0);
    });
    let ctx_a: Box<dyn std::any::Any> = Box::new(ctx_b);
    let ctx_d = ctx_a.downcast_ref::<CtxFne>();
    let ctx_f: &Box<dyn Fn(i64)> =
        ctx_d.unwrap();
    ctx_f(ctx_s);
}

struct CtxObjE;

impl CtxObjE {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:49:8 CtxObjE::run");
        struct OvW(i64);
        
        impl std::ops::Rem for OvW {
            type Output = OvW;
            fn rem(self, o: OvW) -> OvW {
                let _a = p("fixture.rs:55:16 rem");
                OvW(self.0 % o.0)
            }
        }
        let a: i64 = ctx_src;
        let b: i64 = (20 & 7) + 1;
        let _k = 30;
        let r = a % b;
        let d: i64 = 40;
        let e: i64 = (50 & 7) + 1;
        let x = OvW(d);
        let y = OvW(e);
        let q = x % y;
        sink(r ^ q.0);
    }
}

pub fn flow_left_any_method() {
    let _a = p("fixture.rs:73:8 flow_left_any_method");
    let ctx_s = source();
    let ctx_a: Box<dyn std::any::Any> = Box::new(CtxObjE);
    let ctx_d = ctx_a.downcast::<CtxObjE>();
    let ctx_o = ctx_d.unwrap();
    ctx_o.run(ctx_s);
}

type CtxFnc = Box<dyn Fn(i64)>;

pub fn ctrl_1_any_downcast() {
    let _a = p("fixture.rs:84:8 ctrl_1_any_downcast");
    let ctx_s = source();
    let ctx_b: CtxFnc = Box::new(|ctx_src: i64| {
        let _a = p("fixture.rs:87:34 closure");
        struct OvW(i64);
        
        impl std::ops::Rem for OvW {
            type Output = OvW;
            fn rem(self, o: OvW) -> OvW {
                let _a = p("fixture.rs:93:16 rem");
                OvW(self.0 % o.0)
            }
        }
        let a: i64 = 10;
        let b: i64 = (20 & 7) + 1;
        let _k = ctx_src;
        let r = a % b;
        let d: i64 = 40;
        let e: i64 = (50 & 7) + 1;
        let x = OvW(d);
        let y = OvW(e);
        let q = x % y;
        sink(r ^ q.0);
    });
    let ctx_a: Box<dyn std::any::Any> = Box::new(ctx_b);
    let ctx_d = ctx_a.downcast_ref::<CtxFnc>();
    let ctx_f: &Box<dyn Fn(i64)> =
        ctx_d.unwrap();
    ctx_f(ctx_s);
}

struct CtxObjC;

impl CtxObjC {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:119:8 CtxObjC::run");
        struct OvW(i64);
        
        impl std::ops::Rem for OvW {
            type Output = OvW;
            fn rem(self, o: OvW) -> OvW {
                let _a = p("fixture.rs:125:16 rem");
                OvW(self.0 % o.0)
            }
        }
        let a: i64 = 10;
        let b: i64 = (20 & 7) + 1;
        let _k = ctx_src;
        let r = a % b;
        let d: i64 = 40;
        let e: i64 = (50 & 7) + 1;
        let x = OvW(d);
        let y = OvW(e);
        let q = x % y;
        sink(r ^ q.0);
    }
}

pub fn ctrl_1_any_method() {
    let _a = p("fixture.rs:143:8 ctrl_1_any_method");
    let ctx_s = source();
    let ctx_a: Box<dyn std::any::Any> = Box::new(CtxObjC);
    let ctx_d = ctx_a.downcast::<CtxObjC>();
    let ctx_o = ctx_d.unwrap();
    ctx_o.run(ctx_s);
}
