use crate::rt::{p, t};

pub fn fixture() {
    let _a = p("fixture.rs:3:8 fixture");
    t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{sink, source};

type CtxFne = Box<dyn Fn(i64) -> i64>;

pub fn flow_hygiene_arg_any_downcast() {
    let _a = p("fixture.rs:14:8 flow_hygiene_arg_any_downcast");
    let ctx_s = source();
    let ctx_b: CtxFne = Box::new(|ctx_src: i64| -> i64 {
        let _a = p("fixture.rs:17:34 closure");
        macro_rules! shadow {
            ($e:expr, $skip:expr) => { { let x = -5; $e + &x } };
        }
        macro_rules! make {
            ($i:ident, $v:expr) => { let $i = $v; };
        }
        let x: i64 = ctx_src;
        let u: i64 = 30;
        let r = shadow!(x, u);
        make!(y, 20);
        r + &y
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
    let _a = p("fixture.rs:41:8 ctrl_1_any_downcast");
    let ctx_s = source();
    let ctx_b: CtxFnc = Box::new(|ctx_src: i64| -> i64 {
        let _a = p("fixture.rs:44:34 closure");
        macro_rules! shadow {
            ($e:expr, $skip:expr) => { { let x = -5; $e + &x } };
        }
        macro_rules! make {
            ($i:ident, $v:expr) => { let $i = $v; };
        }
        let x: i64 = 10;
        let u: i64 = ctx_src;
        let r = shadow!(x, u);
        make!(y, 20);
        r + &y
    });
    let ctx_a: Box<dyn std::any::Any> = Box::new(ctx_b);
    let ctx_d = ctx_a.downcast_ref::<CtxFnc>();
    let ctx_f: &Box<dyn Fn(i64) -> i64> =
        ctx_d.unwrap();
    let ctx_r = ctx_f(ctx_s);
    sink(ctx_r);
}
