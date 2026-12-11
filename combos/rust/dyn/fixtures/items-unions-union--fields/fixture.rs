use crate::rt::{p, t};

pub fn fixture() {
    let _a = p("fixture.rs:3:8 fixture");
    t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{sink, source};

type CtxFne = Box<dyn Fn(i64)>;

pub fn flow_overlap_any_downcast() {
    let _a = p("fixture.rs:14:8 flow_overlap_any_downcast");
    let ctx_s = source();
    let ctx_b: CtxFne = Box::new(|ctx_src: i64| {
        let _a = p("fixture.rs:17:34 closure");
        union FlU {
            i: i64,
            u: u64,
        }
        let w = FlU { i: ctx_src };
        let u: i64 = 20;
        let r = unsafe { w.u };
        let s = r as i64;
        sink(s);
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
        let _a = p("fixture.rs:39:8 CtxObjE::run");
        union FlU {
            i: i64,
            u: u64,
        }
        let w = FlU { i: ctx_src };
        let u: i64 = 20;
        let r = unsafe { w.u };
        let s = r as i64;
        sink(s);
    }
}

pub fn flow_overlap_any_method() {
    let _a = p("fixture.rs:53:8 flow_overlap_any_method");
    let ctx_s = source();
    let ctx_a: Box<dyn std::any::Any> = Box::new(CtxObjE);
    let ctx_d = ctx_a.downcast::<CtxObjE>();
    let ctx_o = ctx_d.unwrap();
    ctx_o.run(ctx_s);
}

type CtxFnc = Box<dyn Fn(i64)>;

pub fn ctrl_1_any_downcast() {
    let _a = p("fixture.rs:64:8 ctrl_1_any_downcast");
    let ctx_s = source();
    let ctx_b: CtxFnc = Box::new(|ctx_src: i64| {
        let _a = p("fixture.rs:67:34 closure");
        union FlU {
            i: i64,
            u: u64,
        }
        let w = FlU { i: 10 };
        let u: i64 = ctx_src;
        let r = unsafe { w.u };
        let s = r as i64;
        sink(s);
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
        let _a = p("fixture.rs:89:8 CtxObjC::run");
        union FlU {
            i: i64,
            u: u64,
        }
        let w = FlU { i: 10 };
        let u: i64 = ctx_src;
        let r = unsafe { w.u };
        let s = r as i64;
        sink(s);
    }
}

pub fn ctrl_1_any_method() {
    let _a = p("fixture.rs:103:8 ctrl_1_any_method");
    let ctx_s = source();
    let ctx_a: Box<dyn std::any::Any> = Box::new(CtxObjC);
    let ctx_d = ctx_a.downcast::<CtxObjC>();
    let ctx_o = ctx_d.unwrap();
    ctx_o.run(ctx_s);
}
