use crate::rt::{p, t};

pub fn fixture() {
    let _a = p("fixture.rs:3:8 fixture");
    t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{sink, sink_string, source, source_string};

#[allow(improper_ctypes_definitions)]
extern "C" fn flow_arg_any_downcast_ext(x: i64) -> i64 { x }

type CtxFne = Box<dyn Fn(i64)>;

pub fn flow_arg_any_downcast() {
    let _a = p("fixture.rs:17:8 flow_arg_any_downcast");
    let ctx_s = source();
    let ctx_b: CtxFne = Box::new(|ctx_src: i64| {
        let _a = p("fixture.rs:20:34 closure");
        let a: i64 = ctx_src;
        let u: i64 = 20;
        #[allow(improper_ctypes_definitions)]
        let f: unsafe extern "C" fn(i64) -> i64 = flow_arg_any_downcast_ext;
        let r = unsafe { f(a) };
        sink(r);
    });
    let ctx_a: Box<dyn std::any::Any> = Box::new(ctx_b);
    let ctx_d = ctx_a.downcast_ref::<CtxFne>();
    let ctx_f: &Box<dyn Fn(i64)> =
        ctx_d.unwrap();
    ctx_f(ctx_s);
}

#[allow(improper_ctypes_definitions)]
extern "C" fn flow_arg_any_method_ext(x: i64) -> i64 { x }

struct CtxObjE;

impl CtxObjE {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:42:8 CtxObjE::run");
        let a: i64 = ctx_src;
        let u: i64 = 20;
        #[allow(improper_ctypes_definitions)]
        let f: unsafe extern "C" fn(i64) -> i64 = flow_arg_any_method_ext;
        let r = unsafe { f(a) };
        sink(r);
    }
}

pub fn flow_arg_any_method() {
    let _a = p("fixture.rs:53:8 flow_arg_any_method");
    let ctx_s = source();
    let ctx_a: Box<dyn std::any::Any> = Box::new(CtxObjE);
    let ctx_d = ctx_a.downcast::<CtxObjE>();
    let ctx_o = ctx_d.unwrap();
    ctx_o.run(ctx_s);
}

#[allow(improper_ctypes_definitions)]
extern "C" fn ctrl_1_any_downcast_ext(x: i64) -> i64 { x }

type CtxFnc = Box<dyn Fn(i64)>;

pub fn ctrl_1_any_downcast() {
    let _a = p("fixture.rs:67:8 ctrl_1_any_downcast");
    let ctx_s = source();
    let ctx_b: CtxFnc = Box::new(|ctx_src: i64| {
        let _a = p("fixture.rs:70:34 closure");
        let a: i64 = 10;
        let u: i64 = ctx_src;
        #[allow(improper_ctypes_definitions)]
        let f: unsafe extern "C" fn(i64) -> i64 = ctrl_1_any_downcast_ext;
        let r = unsafe { f(a) };
        sink(r);
    });
    let ctx_a: Box<dyn std::any::Any> = Box::new(ctx_b);
    let ctx_d = ctx_a.downcast_ref::<CtxFnc>();
    let ctx_f: &Box<dyn Fn(i64)> =
        ctx_d.unwrap();
    ctx_f(ctx_s);
}

#[allow(improper_ctypes_definitions)]
extern "C" fn ctrl_1_any_method_ext(x: i64) -> i64 { x }

struct CtxObjC;

impl CtxObjC {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:92:8 CtxObjC::run");
        let a: i64 = 10;
        let u: i64 = ctx_src;
        #[allow(improper_ctypes_definitions)]
        let f: unsafe extern "C" fn(i64) -> i64 = ctrl_1_any_method_ext;
        let r = unsafe { f(a) };
        sink(r);
    }
}

pub fn ctrl_1_any_method() {
    let _a = p("fixture.rs:103:8 ctrl_1_any_method");
    let ctx_s = source();
    let ctx_a: Box<dyn std::any::Any> = Box::new(CtxObjC);
    let ctx_d = ctx_a.downcast::<CtxObjC>();
    let ctx_o = ctx_d.unwrap();
    ctx_o.run(ctx_s);
}

#[allow(improper_ctypes_definitions)]
extern "C" fn flow_arg_string_any_downcast_ext(x: String) -> String { x }

type CtxFnse = Box<dyn Fn(String)>;

pub fn flow_arg_string_any_downcast() {
    let _a = p("fixture.rs:117:8 flow_arg_string_any_downcast");
    let ctx_s = source_string();
    let ctx_b: CtxFnse = Box::new(|ctx_src: String| {
        let _a = p("fixture.rs:120:35 closure");
        let a: String = ctx_src;
        let u: String = "c20".to_string();
        #[allow(improper_ctypes_definitions)]
        let f: unsafe extern "C" fn(String) -> String = flow_arg_string_any_downcast_ext;
        let r = unsafe { f(a) };
        sink_string(r);
    });
    let ctx_a: Box<dyn std::any::Any> = Box::new(ctx_b);
    let ctx_d = ctx_a.downcast_ref::<CtxFnse>();
    let ctx_f: &Box<dyn Fn(String)> =
        ctx_d.unwrap();
    ctx_f(ctx_s);
}

#[allow(improper_ctypes_definitions)]
extern "C" fn flow_arg_string_any_method_ext(x: String) -> String { x }

struct CtxObjSE;

impl CtxObjSE {
    fn run(&self, ctx_src: String) {
        let _a = p("fixture.rs:142:8 CtxObjSE::run");
        let a: String = ctx_src;
        let u: String = "c20".to_string();
        #[allow(improper_ctypes_definitions)]
        let f: unsafe extern "C" fn(String) -> String = flow_arg_string_any_method_ext;
        let r = unsafe { f(a) };
        sink_string(r);
    }
}

pub fn flow_arg_string_any_method() {
    let _a = p("fixture.rs:153:8 flow_arg_string_any_method");
    let ctx_s = source_string();
    let ctx_a: Box<dyn std::any::Any> = Box::new(CtxObjSE);
    let ctx_d = ctx_a.downcast::<CtxObjSE>();
    let ctx_o = ctx_d.unwrap();
    ctx_o.run(ctx_s);
}

#[allow(improper_ctypes_definitions)]
extern "C" fn ctrl_2_any_downcast_ext(x: String) -> String { x }

type CtxFnsc = Box<dyn Fn(String)>;

pub fn ctrl_2_any_downcast() {
    let _a = p("fixture.rs:167:8 ctrl_2_any_downcast");
    let ctx_s = source_string();
    let ctx_b: CtxFnsc = Box::new(|ctx_src: String| {
        let _a = p("fixture.rs:170:35 closure");
        let a: String = "c10".to_string();
        let u: String = ctx_src;
        #[allow(improper_ctypes_definitions)]
        let f: unsafe extern "C" fn(String) -> String = ctrl_2_any_downcast_ext;
        let r = unsafe { f(a) };
        sink_string(r);
    });
    let ctx_a: Box<dyn std::any::Any> = Box::new(ctx_b);
    let ctx_d = ctx_a.downcast_ref::<CtxFnsc>();
    let ctx_f: &Box<dyn Fn(String)> =
        ctx_d.unwrap();
    ctx_f(ctx_s);
}

#[allow(improper_ctypes_definitions)]
extern "C" fn ctrl_2_any_method_ext(x: String) -> String { x }

struct CtxObjSC;

impl CtxObjSC {
    fn run(&self, ctx_src: String) {
        let _a = p("fixture.rs:192:8 CtxObjSC::run");
        let a: String = "c10".to_string();
        let u: String = ctx_src;
        #[allow(improper_ctypes_definitions)]
        let f: unsafe extern "C" fn(String) -> String = ctrl_2_any_method_ext;
        let r = unsafe { f(a) };
        sink_string(r);
    }
}

pub fn ctrl_2_any_method() {
    let _a = p("fixture.rs:203:8 ctrl_2_any_method");
    let ctx_s = source_string();
    let ctx_a: Box<dyn std::any::Any> = Box::new(CtxObjSC);
    let ctx_d = ctx_a.downcast::<CtxObjSC>();
    let ctx_o = ctx_d.unwrap();
    ctx_o.run(ctx_s);
}
