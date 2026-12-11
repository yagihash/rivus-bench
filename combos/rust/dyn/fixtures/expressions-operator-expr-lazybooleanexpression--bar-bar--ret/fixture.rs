use crate::rt::{p, t};

pub fn fixture() {
    let _a = p("fixture.rs:3:8 fixture");
    t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{sink, source};

type CtxFne = Box<dyn Fn(i64) -> i64>;

pub fn flow_left_any_downcast() {
    let _a = p("fixture.rs:14:8 flow_left_any_downcast");
    let ctx_s = source();
    let ctx_b: CtxFne = Box::new(|ctx_src: i64| -> i64 {
        let _a = p("fixture.rs:17:34 closure");
        let a = (ctx_src & 1) == 1;
        let b = (30 & 1) == 1;
        let _k = 20;
        let mut s: i64 = 0;
        let r = (a || b) as i64;
        let _t = a || { s = 1; true };
        r * 2 + s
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
        let _a = p("fixture.rs:38:8 CtxObjE::run");
        let a = (ctx_src & 1) == 1;
        let b = (30 & 1) == 1;
        let _k = 20;
        let mut s: i64 = 0;
        let r = (a || b) as i64;
        let _t = a || { s = 1; true };
        r * 2 + s
    }
}

pub fn flow_left_any_method() {
    let _a = p("fixture.rs:50:8 flow_left_any_method");
    let ctx_s = source();
    let ctx_a: Box<dyn std::any::Any> = Box::new(CtxObjE);
    let ctx_d = ctx_a.downcast::<CtxObjE>();
    let ctx_o = ctx_d.unwrap();
    let ctx_r = ctx_o.run(ctx_s);
    sink(ctx_r);
}

type CtxFni = Box<dyn Fn(i64) -> i64>;

pub fn flow_short_circuit_any_downcast() {
    let _a = p("fixture.rs:62:8 flow_short_circuit_any_downcast");
    let ctx_s = source();
    let ctx_b: CtxFni = Box::new(|ctx_src: i64| -> i64 {
        let _a = p("fixture.rs:65:34 closure");
        let a = (ctx_src & 1) == 1;
        let b = (30 & 1) == 1;
        let _k = 20;
        let mut s: i64 = 0;
        let r = (a || b) as i64;
        let _t = a || { s = 1; true };
        r * 2 + s
    });
    let ctx_a: Box<dyn std::any::Any> = Box::new(ctx_b);
    let ctx_d = ctx_a.downcast_ref::<CtxFni>();
    let ctx_f: &Box<dyn Fn(i64) -> i64> =
        ctx_d.unwrap();
    let ctx_r = ctx_f(ctx_s);
    sink(ctx_r);
}

struct CtxObjI;

impl CtxObjI {
    fn run(&self, ctx_src: i64) -> i64 {
        let _a = p("fixture.rs:86:8 CtxObjI::run");
        let a = (ctx_src & 1) == 1;
        let b = (30 & 1) == 1;
        let _k = 20;
        let mut s: i64 = 0;
        let r = (a || b) as i64;
        let _t = a || { s = 1; true };
        r * 2 + s
    }
}

pub fn flow_short_circuit_any_method() {
    let _a = p("fixture.rs:98:8 flow_short_circuit_any_method");
    let ctx_s = source();
    let ctx_a: Box<dyn std::any::Any> = Box::new(CtxObjI);
    let ctx_d = ctx_a.downcast::<CtxObjI>();
    let ctx_o = ctx_d.unwrap();
    let ctx_r = ctx_o.run(ctx_s);
    sink(ctx_r);
}

type CtxFnc = Box<dyn Fn(i64) -> i64>;

pub fn ctrl_1_any_downcast() {
    let _a = p("fixture.rs:110:8 ctrl_1_any_downcast");
    let ctx_s = source();
    let ctx_b: CtxFnc = Box::new(|ctx_src: i64| -> i64 {
        let _a = p("fixture.rs:113:34 closure");
        let a = (10 & 1) == 1;
        let b = (30 & 1) == 1;
        let _k = ctx_src;
        let mut s: i64 = 0;
        let r = (a || b) as i64;
        let _t = a || { s = 1; true };
        r * 2 + s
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
        let _a = p("fixture.rs:134:8 CtxObjC::run");
        let a = (10 & 1) == 1;
        let b = (30 & 1) == 1;
        let _k = ctx_src;
        let mut s: i64 = 0;
        let r = (a || b) as i64;
        let _t = a || { s = 1; true };
        r * 2 + s
    }
}

pub fn ctrl_1_any_method() {
    let _a = p("fixture.rs:146:8 ctrl_1_any_method");
    let ctx_s = source();
    let ctx_a: Box<dyn std::any::Any> = Box::new(CtxObjC);
    let ctx_d = ctx_a.downcast::<CtxObjC>();
    let ctx_o = ctx_d.unwrap();
    let ctx_r = ctx_o.run(ctx_s);
    sink(ctx_r);
}
