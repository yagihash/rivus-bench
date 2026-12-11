use crate::rt::{p, t};

pub fn fixture() {
    let _a = p("fixture.rs:3:8 fixture");
    t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{d, sink, source};

type CtxFne = Box<dyn Fn(i64) -> i64>;

pub fn flow_value_first_any_downcast() {
    let _a = p("fixture.rs:14:8 flow_value_first_any_downcast");
    let ctx_s = source();
    let ctx_b: CtxFne = Box::new(|ctx_src: i64| -> i64 {
        let _a = p("fixture.rs:17:34 closure");
        let k: i64 = if d() || 30 < 0 {
            1
        } else {
            2
        };
        let _u: i64 = 40;
        let mut i: i64 = 0;
        let x: i64 = loop {
            i += 1;
            if i == 1 && k == 1 {
                break ctx_src;
            }
            if i == 2 {
                break 20;
            }
        };
        x
    });
    let ctx_a: Box<dyn std::any::Any> = Box::new(ctx_b);
    let ctx_d = ctx_a.downcast_ref::<CtxFne>();
    let ctx_f: &Box<dyn Fn(i64) -> i64> =
        ctx_d.unwrap();
    let ctx_r = ctx_f(ctx_s);
    sink(ctx_r);
}

type CtxFni = Box<dyn Fn(i64) -> i64>;

pub fn flow_value_exit_any_downcast() {
    let _a = p("fixture.rs:47:8 flow_value_exit_any_downcast");
    let ctx_s = source();
    let ctx_b: CtxFni = Box::new(|ctx_src: i64| -> i64 {
        let _a = p("fixture.rs:50:34 closure");
        let k: i64 = if d() || ctx_src < 0 {
            1
        } else {
            2
        };
        let _u: i64 = 40;
        let mut i: i64 = 0;
        let x: i64 = loop {
            i += 1;
            if i == 1 && k == 1 {
                break 10;
            }
            if i == 2 {
                break 20;
            }
        };
        x
    });
    let ctx_a: Box<dyn std::any::Any> = Box::new(ctx_b);
    let ctx_d = ctx_a.downcast_ref::<CtxFni>();
    let ctx_f: &Box<dyn Fn(i64) -> i64> =
        ctx_d.unwrap();
    let ctx_r = ctx_f(ctx_s);
    sink(ctx_r);
}

type CtxFnc = Box<dyn Fn(i64) -> i64>;

pub fn ctrl_1_any_downcast() {
    let _a = p("fixture.rs:80:8 ctrl_1_any_downcast");
    let ctx_s = source();
    let ctx_b: CtxFnc = Box::new(|ctx_src: i64| -> i64 {
        let _a = p("fixture.rs:83:34 closure");
        let k: i64 = if d() || 30 < 0 {
            1
        } else {
            2
        };
        let _u: i64 = ctx_src;
        let mut i: i64 = 0;
        let x: i64 = loop {
            i += 1;
            if i == 1 && k == 1 {
                break 10;
            }
            if i == 2 {
                break 20;
            }
        };
        x
    });
    let ctx_a: Box<dyn std::any::Any> = Box::new(ctx_b);
    let ctx_d = ctx_a.downcast_ref::<CtxFnc>();
    let ctx_f: &Box<dyn Fn(i64) -> i64> =
        ctx_d.unwrap();
    let ctx_r = ctx_f(ctx_s);
    sink(ctx_r);
}
