use crate::rt::{p, t};

pub fn fixture() {
    let _a = p("fixture.rs:3:8 fixture");
    t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{d, sink, source};

type CtxFne = Box<dyn Fn(i64) -> i64>;

pub fn flow_let_copy_any_downcast() {
    let _a = p("fixture.rs:14:8 flow_let_copy_any_downcast");
    let ctx_s = source();
    let ctx_b: CtxFne = Box::new(|ctx_src: i64| -> i64 {
        let _a = p("fixture.rs:17:34 closure");
        let x: i64 = ctx_src;
        let y = x;
        let x: i64 = 20;
        let _u: i64 = 30;
        let z = if d() {
            y
        } else {
            x
        };
        z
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
        let _a = p("fixture.rs:41:8 CtxObjE::run");
        let x: i64 = ctx_src;
        let y = x;
        let x: i64 = 20;
        let _u: i64 = 30;
        let z = if d() {
            y
        } else {
            x
        };
        z
    }
}

pub fn flow_let_copy_any_method() {
    let _a = p("fixture.rs:56:8 flow_let_copy_any_method");
    let ctx_s = source();
    let ctx_a: Box<dyn std::any::Any> = Box::new(CtxObjE);
    let ctx_d = ctx_a.downcast::<CtxObjE>();
    let ctx_o = ctx_d.unwrap();
    let ctx_r = ctx_o.run(ctx_s);
    sink(ctx_r);
}

type CtxFnc = Box<dyn Fn(i64) -> i64>;

pub fn ctrl_1_any_downcast() {
    let _a = p("fixture.rs:68:8 ctrl_1_any_downcast");
    let ctx_s = source();
    let ctx_b: CtxFnc = Box::new(|ctx_src: i64| -> i64 {
        let _a = p("fixture.rs:71:34 closure");
        let x: i64 = 10;
        let y = x;
        let x: i64 = 20;
        let _u: i64 = ctx_src;
        let z = if d() {
            y
        } else {
            x
        };
        z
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
        let _a = p("fixture.rs:95:8 CtxObjC::run");
        let x: i64 = 10;
        let y = x;
        let x: i64 = 20;
        let _u: i64 = ctx_src;
        let z = if d() {
            y
        } else {
            x
        };
        z
    }
}

pub fn ctrl_1_any_method() {
    let _a = p("fixture.rs:110:8 ctrl_1_any_method");
    let ctx_s = source();
    let ctx_a: Box<dyn std::any::Any> = Box::new(CtxObjC);
    let ctx_d = ctx_a.downcast::<CtxObjC>();
    let ctx_o = ctx_d.unwrap();
    let ctx_r = ctx_o.run(ctx_s);
    sink(ctx_r);
}
