use crate::rt::{p, t};

pub fn fixture() {
    let _a = p("fixture.rs:3:8 fixture");
    t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{sink, sink_string, source, source_string};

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

type CtxFne = Box<dyn Fn(i64)>;

pub fn flow_arg_any_downcast() {
    let _a = p("fixture.rs:29:8 flow_arg_any_downcast");
    let ctx_s = source();
    let ctx_b: CtxFne = Box::new(|ctx_src: i64| {
        let _a = p("fixture.rs:32:34 closure");
        let a: i64 = ctx_src;
        let u: i64 = 20;
        let r = unsafe { flow_arg_any_downcast_ffi::flow_arg_any_downcast_id(a) };
        sink(r);
    });
    let ctx_a: Box<dyn std::any::Any> = Box::new(ctx_b);
    let ctx_d = ctx_a.downcast_ref::<CtxFne>();
    let ctx_f: &Box<dyn Fn(i64)> =
        ctx_d.unwrap();
    ctx_f(ctx_s);
}

#[allow(improper_ctypes_definitions)]
#[unsafe(export_name = "ctrl_1_any_downcast_id")]
extern "C"
fn ctrl_1_any_downcast_id(x: i64) -> i64 {
    let _a = p("fixture.rs:49:4 ctrl_1_any_downcast_id");
    x
}

mod ctrl_1_any_downcast_ffi {
    #[allow(improper_ctypes)]
    unsafe extern "C" {
        pub unsafe fn ctrl_1_any_downcast_id(x: i64) -> i64;
    }
}

type CtxFnc = Box<dyn Fn(i64)>;

pub fn ctrl_1_any_downcast() {
    let _a = p("fixture.rs:63:8 ctrl_1_any_downcast");
    let ctx_s = source();
    let ctx_b: CtxFnc = Box::new(|ctx_src: i64| {
        let _a = p("fixture.rs:66:34 closure");
        let a: i64 = 10;
        let u: i64 = ctx_src;
        let r = unsafe { ctrl_1_any_downcast_ffi::ctrl_1_any_downcast_id(a) };
        sink(r);
    });
    let ctx_a: Box<dyn std::any::Any> = Box::new(ctx_b);
    let ctx_d = ctx_a.downcast_ref::<CtxFnc>();
    let ctx_f: &Box<dyn Fn(i64)> =
        ctx_d.unwrap();
    ctx_f(ctx_s);
}

#[allow(improper_ctypes_definitions)]
#[unsafe(export_name = "flow_arg_string_any_downcast_id")]
extern "C"
fn flow_arg_string_any_downcast_id(x: String) -> String {
    let _a = p("fixture.rs:83:4 flow_arg_string_any_downcast_id");
    x
}

mod flow_arg_string_any_downcast_ffi {
    #[allow(improper_ctypes)]
    unsafe extern "C" {
        pub unsafe fn flow_arg_string_any_downcast_id(x: String) -> String;
    }
}

type CtxFnse = Box<dyn Fn(String)>;

pub fn flow_arg_string_any_downcast() {
    let _a = p("fixture.rs:97:8 flow_arg_string_any_downcast");
    let ctx_s = source_string();
    let ctx_b: CtxFnse = Box::new(|ctx_src: String| {
        let _a = p("fixture.rs:100:35 closure");
        let a: String = ctx_src;
        let u: String = "c20".to_string();
        let r = unsafe { flow_arg_string_any_downcast_ffi::flow_arg_string_any_downcast_id(a) };
        sink_string(r);
    });
    let ctx_a: Box<dyn std::any::Any> = Box::new(ctx_b);
    let ctx_d = ctx_a.downcast_ref::<CtxFnse>();
    let ctx_f: &Box<dyn Fn(String)> =
        ctx_d.unwrap();
    ctx_f(ctx_s);
}

#[allow(improper_ctypes_definitions)]
#[unsafe(export_name = "ctrl_2_any_downcast_id")]
extern "C"
fn ctrl_2_any_downcast_id(x: String) -> String {
    let _a = p("fixture.rs:117:4 ctrl_2_any_downcast_id");
    x
}

mod ctrl_2_any_downcast_ffi {
    #[allow(improper_ctypes)]
    unsafe extern "C" {
        pub unsafe fn ctrl_2_any_downcast_id(x: String) -> String;
    }
}

type CtxFnsc = Box<dyn Fn(String)>;

pub fn ctrl_2_any_downcast() {
    let _a = p("fixture.rs:131:8 ctrl_2_any_downcast");
    let ctx_s = source_string();
    let ctx_b: CtxFnsc = Box::new(|ctx_src: String| {
        let _a = p("fixture.rs:134:35 closure");
        let a: String = "c10".to_string();
        let u: String = ctx_src;
        let r = unsafe { ctrl_2_any_downcast_ffi::ctrl_2_any_downcast_id(a) };
        sink_string(r);
    });
    let ctx_a: Box<dyn std::any::Any> = Box::new(ctx_b);
    let ctx_d = ctx_a.downcast_ref::<CtxFnsc>();
    let ctx_f: &Box<dyn Fn(String)> =
        ctx_d.unwrap();
    ctx_f(ctx_s);
}
