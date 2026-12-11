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
#[unsafe(export_name = "flow_arg_any_method_id")]
extern "C"
fn flow_arg_any_method_id(x: i64) -> i64 {
    let _a = p("fixture.rs:50:4 flow_arg_any_method_id");
    x
}

mod flow_arg_any_method_ffi {
    #[allow(improper_ctypes)]
    unsafe extern "C" {
        pub unsafe fn flow_arg_any_method_id(x: i64) -> i64;
    }
}

struct CtxObjE;

impl CtxObjE {
    fn run(&self, ctx_src: i64) -> i64 {
        let _a = p("fixture.rs:65:8 CtxObjE::run");
        let a: i64 = ctx_src;
        let u: i64 = 20;
        let r = unsafe { flow_arg_any_method_ffi::flow_arg_any_method_id(a) };
        r
    }
}

pub fn flow_arg_any_method() {
    let _a = p("fixture.rs:74:8 flow_arg_any_method");
    let ctx_s = source();
    let ctx_a: Box<dyn std::any::Any> = Box::new(CtxObjE);
    let ctx_d = ctx_a.downcast::<CtxObjE>();
    let ctx_o = ctx_d.unwrap();
    let ctx_r = ctx_o.run(ctx_s);
    sink(ctx_r);
}

#[allow(improper_ctypes_definitions)]
#[unsafe(export_name = "ctrl_1_any_downcast_id")]
extern "C"
fn ctrl_1_any_downcast_id(x: i64) -> i64 {
    let _a = p("fixture.rs:87:4 ctrl_1_any_downcast_id");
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
    let _a = p("fixture.rs:101:8 ctrl_1_any_downcast");
    let ctx_s = source();
    let ctx_b: CtxFnc = Box::new(|ctx_src: i64| -> i64 {
        let _a = p("fixture.rs:104:34 closure");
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

#[allow(improper_ctypes_definitions)]
#[unsafe(export_name = "ctrl_1_any_method_id")]
extern "C"
fn ctrl_1_any_method_id(x: i64) -> i64 {
    let _a = p("fixture.rs:122:4 ctrl_1_any_method_id");
    x
}

mod ctrl_1_any_method_ffi {
    #[allow(improper_ctypes)]
    unsafe extern "C" {
        pub unsafe fn ctrl_1_any_method_id(x: i64) -> i64;
    }
}

struct CtxObjC;

impl CtxObjC {
    fn run(&self, ctx_src: i64) -> i64 {
        let _a = p("fixture.rs:137:8 CtxObjC::run");
        let a: i64 = 10;
        let u: i64 = ctx_src;
        let r = unsafe { ctrl_1_any_method_ffi::ctrl_1_any_method_id(a) };
        r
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
