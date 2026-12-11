use crate::rt::{p, t};

pub fn fixture() {
    let _a = p("fixture.rs:3:8 fixture");
    t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{d, sink, source};

type CtxFne = Box<dyn Fn(i64)>;

pub fn flow_range_value_any_downcast() {
    let _a = p("fixture.rs:14:8 flow_range_value_any_downcast");
    let ctx_s = source();
    let ctx_b: CtxFne = Box::new(|ctx_src: i64| {
        let _a = p("fixture.rs:17:34 closure");
        let c: i64 = if d() {
            ctx_src
        } else {
            -5
        };
        let x: i64 = match c {
            n @ 0.. => n,
            _ => 10,
        };
        let _u: i64 = 30;
        sink(x);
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
        let _a = p("fixture.rs:41:8 CtxObjE::run");
        let c: i64 = if d() {
            ctx_src
        } else {
            -5
        };
        let x: i64 = match c {
            n @ 0.. => n,
            _ => 10,
        };
        let _u: i64 = 30;
        sink(x);
    }
}

pub fn flow_range_value_any_method() {
    let _a = p("fixture.rs:57:8 flow_range_value_any_method");
    let ctx_s = source();
    let ctx_a: Box<dyn std::any::Any> = Box::new(CtxObjE);
    let ctx_d = ctx_a.downcast::<CtxObjE>();
    let ctx_o = ctx_d.unwrap();
    ctx_o.run(ctx_s);
}

type CtxFnc = Box<dyn Fn(i64)>;

pub fn ctrl_1_any_downcast() {
    let _a = p("fixture.rs:68:8 ctrl_1_any_downcast");
    let ctx_s = source();
    let ctx_b: CtxFnc = Box::new(|ctx_src: i64| {
        let _a = p("fixture.rs:71:34 closure");
        let c: i64 = if d() {
            20
        } else {
            -5
        };
        let x: i64 = match c {
            n @ 0.. => n,
            _ => 10,
        };
        let _u: i64 = ctx_src;
        sink(x);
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
        let _a = p("fixture.rs:95:8 CtxObjC::run");
        let c: i64 = if d() {
            20
        } else {
            -5
        };
        let x: i64 = match c {
            n @ 0.. => n,
            _ => 10,
        };
        let _u: i64 = ctx_src;
        sink(x);
    }
}

pub fn ctrl_1_any_method() {
    let _a = p("fixture.rs:111:8 ctrl_1_any_method");
    let ctx_s = source();
    let ctx_a: Box<dyn std::any::Any> = Box::new(CtxObjC);
    let ctx_d = ctx_a.downcast::<CtxObjC>();
    let ctx_o = ctx_d.unwrap();
    ctx_o.run(ctx_s);
}
