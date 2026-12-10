use crate::rt::{p, t};

pub fn fixture() {
    let _a = p("fixture.rs:3:8 fixture");
    t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{sink, source};

type CtxFne = Box<dyn Fn(i64) -> i64>;

pub fn flow_arg_any_downcast() {
    let _a = p("fixture.rs:14:8 flow_arg_any_downcast");
    let ctx_s = source();
    let ctx_b: CtxFne = Box::new(|ctx_src: i64| -> i64 {
        let _a = p("fixture.rs:17:34 closure");
        fn ov_first<T>(a: T, _b: T) -> T {
            let _a = p("fixture.rs:19:12 ov_first");
            a
        }
        let a: i64 = ctx_src;
        let b: i64 = 20;
        let apply = |f: fn(i64, i64) -> i64, x: i64, y: i64| {
            let _a = p("fixture.rs:25:21 closure");
            f(x, y)
        };
        let r = apply(ov_first, a, b);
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
        fn ov_first<T>(a: T, _b: T) -> T {
            let _a = p("fixture.rs:47:12 ov_first");
            a
        }
        let a: i64 = 10;
        let b: i64 = ctx_src;
        let apply = |f: fn(i64, i64) -> i64, x: i64, y: i64| {
            let _a = p("fixture.rs:53:21 closure");
            f(x, y)
        };
        let r = apply(ov_first, a, b);
        r
    });
    let ctx_a: Box<dyn std::any::Any> = Box::new(ctx_b);
    let ctx_d = ctx_a.downcast_ref::<CtxFnc>();
    let ctx_f: &Box<dyn Fn(i64) -> i64> =
        ctx_d.unwrap();
    let ctx_r = ctx_f(ctx_s);
    sink(ctx_r);
}
