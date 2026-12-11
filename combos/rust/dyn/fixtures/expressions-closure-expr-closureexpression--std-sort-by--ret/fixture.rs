use crate::rt::{p, t};

pub fn fixture() {
    let _a = p("fixture.rs:3:8 fixture");
    t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{d, sink, source};

type CtxFne = Box<dyn Fn(i64) -> i64>;

pub fn flow_element_first_any_downcast() {
    let _a = p("fixture.rs:14:8 flow_element_first_any_downcast");
    let ctx_s = source();
    let ctx_b: CtxFne = Box::new(|ctx_src: i64| -> i64 {
        let _a = p("fixture.rs:17:34 closure");
        let i1: i64 = ctx_src;
        let i2: i64 = 20;
        let mut v: [i64; 2] = [i1, i2];
        let u: i64 = 30;
        v.sort_by(|a, b| {
            let _a = p("fixture.rs:23:19 closure");
            a.cmp(b)
        });
        let first = v[0].clone();
        let second = v[1].clone();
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

type CtxFnc = Box<dyn Fn(i64) -> i64>;

pub fn ctrl_1_any_downcast() {
    let _a = p("fixture.rs:42:8 ctrl_1_any_downcast");
    let ctx_s = source();
    let ctx_b: CtxFnc = Box::new(|ctx_src: i64| -> i64 {
        let _a = p("fixture.rs:45:34 closure");
        let i1: i64 = 10;
        let i2: i64 = 20;
        let mut v: [i64; 2] = [i1, i2];
        let u: i64 = ctx_src;
        v.sort_by(|a, b| {
            let _a = p("fixture.rs:51:19 closure");
            a.cmp(b)
        });
        let first = v[0].clone();
        let second = v[1].clone();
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
