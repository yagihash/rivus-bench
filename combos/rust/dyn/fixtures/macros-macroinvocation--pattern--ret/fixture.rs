use crate::rt::{p, t};

pub fn fixture() {
    let _a = p("fixture.rs:3:8 fixture");
    t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{sink, source};

type CtxFni = Box<dyn Fn(i64) -> i64>;

pub fn flow_pattern_arm_any_downcast() {
    let _a = p("fixture.rs:14:8 flow_pattern_arm_any_downcast");
    let ctx_s = source();
    let ctx_b: CtxFni = Box::new(|ctx_src: i64| -> i64 {
        let _a = p("fixture.rs:17:34 closure");
        macro_rules! low {
            ($skip:expr) => { 0..=2 };
        }
        let n = ctx_src & 3;
        let y: i64 = 20;
        let r = match n {
            low!(y) => 0,
            _ => -5,
        };
        r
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
        let _a = p("fixture.rs:41:8 CtxObjI::run");
        macro_rules! low {
            ($skip:expr) => { 0..=2 };
        }
        let n = ctx_src & 3;
        let y: i64 = 20;
        let r = match n {
            low!(y) => 0,
            _ => -5,
        };
        r
    }
}

pub fn flow_pattern_arm_any_method() {
    let _a = p("fixture.rs:56:8 flow_pattern_arm_any_method");
    let ctx_s = source();
    let ctx_a: Box<dyn std::any::Any> = Box::new(CtxObjI);
    let ctx_d = ctx_a.downcast::<CtxObjI>();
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
        macro_rules! low {
            ($skip:expr) => { 0..=2 };
        }
        let n = 10 & 3;
        let y: i64 = ctx_src;
        let r = match n {
            low!(y) => 0,
            _ => -5,
        };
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
        let _a = p("fixture.rs:95:8 CtxObjC::run");
        macro_rules! low {
            ($skip:expr) => { 0..=2 };
        }
        let n = 10 & 3;
        let y: i64 = ctx_src;
        let r = match n {
            low!(y) => 0,
            _ => -5,
        };
        r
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
