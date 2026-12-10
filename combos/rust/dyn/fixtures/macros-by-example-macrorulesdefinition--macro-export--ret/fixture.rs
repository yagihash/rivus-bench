use crate::rt::{p, t};

pub fn fixture() {
    let _a = p("fixture.rs:3:8 fixture");
    t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{sink, source};

#[macro_export]
macro_rules! flow_macro_export_arg_any_downcast_exp {
    ($e:expr) => { $e };
}

type CtxFne = Box<dyn Fn(i64) -> i64>;

pub fn flow_macro_export_arg_any_downcast() {
    let _a = p("fixture.rs:19:8 flow_macro_export_arg_any_downcast");
    let ctx_s = source();
    let ctx_b: CtxFne = Box::new(|ctx_src: i64| -> i64 {
        let _a = p("fixture.rs:22:34 closure");
        let x: i64 = ctx_src;
        let y: i64 = 20;
        let other = crate::flow_macro_export_arg_any_downcast_exp!(y);
        let r = crate::flow_macro_export_arg_any_downcast_exp!(x);
        r
    });
    let ctx_a: Box<dyn std::any::Any> = Box::new(ctx_b);
    let ctx_d = ctx_a.downcast_ref::<CtxFne>();
    let ctx_f: &Box<dyn Fn(i64) -> i64> =
        ctx_d.unwrap();
    let ctx_r = ctx_f(ctx_s);
    sink(ctx_r);
}

#[macro_export]
macro_rules! ctrl_1_any_downcast_exp {
    ($e:expr) => { $e };
}

type CtxFnc = Box<dyn Fn(i64) -> i64>;

pub fn ctrl_1_any_downcast() {
    let _a = p("fixture.rs:45:8 ctrl_1_any_downcast");
    let ctx_s = source();
    let ctx_b: CtxFnc = Box::new(|ctx_src: i64| -> i64 {
        let _a = p("fixture.rs:48:34 closure");
        let x: i64 = 10;
        let y: i64 = ctx_src;
        let other = crate::ctrl_1_any_downcast_exp!(y);
        let r = crate::ctrl_1_any_downcast_exp!(x);
        r
    });
    let ctx_a: Box<dyn std::any::Any> = Box::new(ctx_b);
    let ctx_d = ctx_a.downcast_ref::<CtxFnc>();
    let ctx_f: &Box<dyn Fn(i64) -> i64> =
        ctx_d.unwrap();
    let ctx_r = ctx_f(ctx_s);
    sink(ctx_r);
}
