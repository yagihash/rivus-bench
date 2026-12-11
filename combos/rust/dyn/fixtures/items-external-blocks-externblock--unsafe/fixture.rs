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
#[unsafe(export_name = "flow_arg_any_method_id")]
extern "C"
fn flow_arg_any_method_id(x: i64) -> i64 {
    let _a = p("fixture.rs:49:4 flow_arg_any_method_id");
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
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:64:8 CtxObjE::run");
        let a: i64 = ctx_src;
        let u: i64 = 20;
        let r = unsafe { flow_arg_any_method_ffi::flow_arg_any_method_id(a) };
        sink(r);
    }
}

pub fn flow_arg_any_method() {
    let _a = p("fixture.rs:73:8 flow_arg_any_method");
    let ctx_s = source();
    let ctx_a: Box<dyn std::any::Any> = Box::new(CtxObjE);
    let ctx_d = ctx_a.downcast::<CtxObjE>();
    let ctx_o = ctx_d.unwrap();
    ctx_o.run(ctx_s);
}

#[allow(improper_ctypes_definitions)]
#[unsafe(export_name = "ctrl_1_any_downcast_id")]
extern "C"
fn ctrl_1_any_downcast_id(x: i64) -> i64 {
    let _a = p("fixture.rs:85:4 ctrl_1_any_downcast_id");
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
    let _a = p("fixture.rs:99:8 ctrl_1_any_downcast");
    let ctx_s = source();
    let ctx_b: CtxFnc = Box::new(|ctx_src: i64| {
        let _a = p("fixture.rs:102:34 closure");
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
#[unsafe(export_name = "ctrl_1_any_method_id")]
extern "C"
fn ctrl_1_any_method_id(x: i64) -> i64 {
    let _a = p("fixture.rs:119:4 ctrl_1_any_method_id");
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
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:134:8 CtxObjC::run");
        let a: i64 = 10;
        let u: i64 = ctx_src;
        let r = unsafe { ctrl_1_any_method_ffi::ctrl_1_any_method_id(a) };
        sink(r);
    }
}

pub fn ctrl_1_any_method() {
    let _a = p("fixture.rs:143:8 ctrl_1_any_method");
    let ctx_s = source();
    let ctx_a: Box<dyn std::any::Any> = Box::new(CtxObjC);
    let ctx_d = ctx_a.downcast::<CtxObjC>();
    let ctx_o = ctx_d.unwrap();
    ctx_o.run(ctx_s);
}

#[allow(improper_ctypes_definitions)]
#[unsafe(export_name = "flow_arg_string_any_downcast_id")]
extern "C"
fn flow_arg_string_any_downcast_id(x: String) -> String {
    let _a = p("fixture.rs:155:4 flow_arg_string_any_downcast_id");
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
    let _a = p("fixture.rs:169:8 flow_arg_string_any_downcast");
    let ctx_s = source_string();
    let ctx_b: CtxFnse = Box::new(|ctx_src: String| {
        let _a = p("fixture.rs:172:35 closure");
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
#[unsafe(export_name = "flow_arg_string_any_method_id")]
extern "C"
fn flow_arg_string_any_method_id(x: String) -> String {
    let _a = p("fixture.rs:189:4 flow_arg_string_any_method_id");
    x
}

mod flow_arg_string_any_method_ffi {
    #[allow(improper_ctypes)]
    unsafe extern "C" {
        pub unsafe fn flow_arg_string_any_method_id(x: String) -> String;
    }
}

struct CtxObjSE;

impl CtxObjSE {
    fn run(&self, ctx_src: String) {
        let _a = p("fixture.rs:204:8 CtxObjSE::run");
        let a: String = ctx_src;
        let u: String = "c20".to_string();
        let r = unsafe { flow_arg_string_any_method_ffi::flow_arg_string_any_method_id(a) };
        sink_string(r);
    }
}

pub fn flow_arg_string_any_method() {
    let _a = p("fixture.rs:213:8 flow_arg_string_any_method");
    let ctx_s = source_string();
    let ctx_a: Box<dyn std::any::Any> = Box::new(CtxObjSE);
    let ctx_d = ctx_a.downcast::<CtxObjSE>();
    let ctx_o = ctx_d.unwrap();
    ctx_o.run(ctx_s);
}

#[allow(improper_ctypes_definitions)]
#[unsafe(export_name = "ctrl_2_any_downcast_id")]
extern "C"
fn ctrl_2_any_downcast_id(x: String) -> String {
    let _a = p("fixture.rs:225:4 ctrl_2_any_downcast_id");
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
    let _a = p("fixture.rs:239:8 ctrl_2_any_downcast");
    let ctx_s = source_string();
    let ctx_b: CtxFnsc = Box::new(|ctx_src: String| {
        let _a = p("fixture.rs:242:35 closure");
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

#[allow(improper_ctypes_definitions)]
#[unsafe(export_name = "ctrl_2_any_method_id")]
extern "C"
fn ctrl_2_any_method_id(x: String) -> String {
    let _a = p("fixture.rs:259:4 ctrl_2_any_method_id");
    x
}

mod ctrl_2_any_method_ffi {
    #[allow(improper_ctypes)]
    unsafe extern "C" {
        pub unsafe fn ctrl_2_any_method_id(x: String) -> String;
    }
}

struct CtxObjSC;

impl CtxObjSC {
    fn run(&self, ctx_src: String) {
        let _a = p("fixture.rs:274:8 CtxObjSC::run");
        let a: String = "c10".to_string();
        let u: String = ctx_src;
        let r = unsafe { ctrl_2_any_method_ffi::ctrl_2_any_method_id(a) };
        sink_string(r);
    }
}

pub fn ctrl_2_any_method() {
    let _a = p("fixture.rs:283:8 ctrl_2_any_method");
    let ctx_s = source_string();
    let ctx_a: Box<dyn std::any::Any> = Box::new(CtxObjSC);
    let ctx_d = ctx_a.downcast::<CtxObjSC>();
    let ctx_o = ctx_d.unwrap();
    ctx_o.run(ctx_s);
}
