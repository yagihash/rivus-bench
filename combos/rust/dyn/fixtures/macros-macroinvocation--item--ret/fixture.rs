use crate::rt::{p, t};

pub fn fixture() {
    let _a = p("fixture.rs:3:8 fixture");
    t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{sink, source};

type CtxFne = Box<dyn Fn(i64) -> i64>;

pub fn flow_item_call_any_downcast() {
    let _a = p("fixture.rs:14:8 flow_item_call_any_downcast");
    let ctx_s = source();
    let ctx_b: CtxFne = Box::new(|ctx_src: i64| -> i64 {
        let _a = p("fixture.rs:17:34 closure");
        macro_rules! declare {
            ($skip:expr) => {
                fn alpha(n: i64) -> i64 {
                    let _a = p("fixture.rs:21:20 alpha");
                    n + &-5
                }
            };
        }
        let x: i64 = ctx_src;
        let y: i64 = 20;
        declare!(y);
        let r = alpha(x);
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
    let _a = p("fixture.rs:43:8 ctrl_1_any_downcast");
    let ctx_s = source();
    let ctx_b: CtxFnc = Box::new(|ctx_src: i64| -> i64 {
        let _a = p("fixture.rs:46:34 closure");
        macro_rules! declare {
            ($skip:expr) => {
                fn alpha(n: i64) -> i64 {
                    let _a = p("fixture.rs:50:20 alpha");
                    n + &-5
                }
            };
        }
        let x: i64 = 10;
        let y: i64 = ctx_src;
        declare!(y);
        let r = alpha(x);
        r
    });
    let ctx_a: Box<dyn std::any::Any> = Box::new(ctx_b);
    let ctx_d = ctx_a.downcast_ref::<CtxFnc>();
    let ctx_f: &Box<dyn Fn(i64) -> i64> =
        ctx_d.unwrap();
    let ctx_r = ctx_f(ctx_s);
    sink(ctx_r);
}
