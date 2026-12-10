use crate::rt::{p, t};

pub fn fixture() {
    let _a = p("fixture.rs:3:8 fixture");
    t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{sink, source};

#[allow(improper_ctypes_definitions)]
#[unsafe(export_name = "flow_arg_any_downcast_id")]
extern "C"
fn flow_arg_any_downcast_id(x: i64) -> i64 {
    let _a = p("fixture.rs:15:4 flow_arg_any_downcast_id");
    x
}

mod flow_arg_any_downcast_ffi {
    #[allow(improper_ctypes)]
    unsafe extern "C" {
        pub unsafe fn flow_arg_any_downcast_id(x: i64) -> i64;
    }
}

type CtxFne = Box<dyn Fn(i64) -> i64>;

pub fn flow_arg_any_downcast() {
    let _a = p("fixture.rs:29:8 flow_arg_any_downcast");
    let ctx_s = source();
    let ctx_b: CtxFne = Box::new(|ctx_src: i64| -> i64 {
        let _a = p("fixture.rs:32:34 closure");
        let a: i64 = ctx_src;
        let u: i64 = 20;
        let r = unsafe { flow_arg_any_downcast_ffi::flow_arg_any_downcast_id(a) };
        r
    });
    let ctx_a: Box<dyn std::any::Any> = Box::new(ctx_b);
    let ctx_d = ctx_a.downcast_ref::<CtxFne>();
    let ctx_f: &Box<dyn Fn(i64) -> i64> =
        ctx_d.unwrap();
    let ctx_r = ctx_f(ctx_s);
    sink(ctx_r);
}

#[allow(improper_ctypes_definitions)]
#[unsafe(export_name = "ctrl_1_any_downcast_id")]
extern "C"
fn ctrl_1_any_downcast_id(x: i64) -> i64 {
    let _a = p("fixture.rs:50:4 ctrl_1_any_downcast_id");
    x
}

mod ctrl_1_any_downcast_ffi {
    #[allow(improper_ctypes)]
    unsafe extern "C" {
        pub unsafe fn ctrl_1_any_downcast_id(x: i64) -> i64;
    }
}

type CtxFnc = Box<dyn Fn(i64) -> i64>;

pub fn ctrl_1_any_downcast() {
    let _a = p("fixture.rs:64:8 ctrl_1_any_downcast");
    let ctx_s = source();
    let ctx_b: CtxFnc = Box::new(|ctx_src: i64| -> i64 {
        let _a = p("fixture.rs:67:34 closure");
        let a: i64 = 10;
        let u: i64 = ctx_src;
        let r = unsafe { ctrl_1_any_downcast_ffi::ctrl_1_any_downcast_id(a) };
        r
    });
    let ctx_a: Box<dyn std::any::Any> = Box::new(ctx_b);
    let ctx_d = ctx_a.downcast_ref::<CtxFnc>();
    let ctx_f: &Box<dyn Fn(i64) -> i64> =
        ctx_d.unwrap();
    let ctx_r = ctx_f(ctx_s);
    sink(ctx_r);
}
