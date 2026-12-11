use crate::rt::{p, t};

pub fn fixture() {
    let _a = p("fixture.rs:3:8 fixture");
    t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{d, sink, source};

type CtxFne = Box<dyn Fn(i64) -> i64>;

pub fn flow_first_any_downcast() {
    let _a = p("fixture.rs:14:8 flow_first_any_downcast");
    let ctx_s = source();
    let ctx_b: CtxFne = Box::new(|ctx_src: i64| -> i64 {
        let _a = p("fixture.rs:17:34 closure");
        let _k = 30;
        let x = ctx_src;
        let y = 20;
        let a = [x, y];
        let first = a[0].clone();
        let second = a[1].clone();
        let r = if crate::rt::d() { first } else { second };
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
        let _a = p("fixture.rs:39:8 CtxObjE::run");
        let _k = 30;
        let x = ctx_src;
        let y = 20;
        let a = [x, y];
        let first = a[0].clone();
        let second = a[1].clone();
        let r = if crate::rt::d() { first } else { second };
        r
    }
}

pub fn flow_first_any_method() {
    let _a = p("fixture.rs:52:8 flow_first_any_method");
    let ctx_s = source();
    let ctx_a: Box<dyn std::any::Any> = Box::new(CtxObjE);
    let ctx_d = ctx_a.downcast::<CtxObjE>();
    let ctx_o = ctx_d.unwrap();
    let ctx_r = ctx_o.run(ctx_s);
    sink(ctx_r);
}

type CtxFnc = Box<dyn Fn(i64) -> i64>;

pub fn ctrl_1_any_downcast() {
    let _a = p("fixture.rs:64:8 ctrl_1_any_downcast");
    let ctx_s = source();
    let ctx_b: CtxFnc = Box::new(|ctx_src: i64| -> i64 {
        let _a = p("fixture.rs:67:34 closure");
        let _k = ctx_src;
        let x = 10;
        let y = 20;
        let a = [x, y];
        let first = a[0].clone();
        let second = a[1].clone();
        let r = if crate::rt::d() { first } else { second };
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
        let _a = p("fixture.rs:89:8 CtxObjC::run");
        let _k = ctx_src;
        let x = 10;
        let y = 20;
        let a = [x, y];
        let first = a[0].clone();
        let second = a[1].clone();
        let r = if crate::rt::d() { first } else { second };
        r
    }
}

pub fn ctrl_1_any_method() {
    let _a = p("fixture.rs:102:8 ctrl_1_any_method");
    let ctx_s = source();
    let ctx_a: Box<dyn std::any::Any> = Box::new(CtxObjC);
    let ctx_d = ctx_a.downcast::<CtxObjC>();
    let ctx_o = ctx_d.unwrap();
    let ctx_r = ctx_o.run(ctx_s);
    sink(ctx_r);
}
