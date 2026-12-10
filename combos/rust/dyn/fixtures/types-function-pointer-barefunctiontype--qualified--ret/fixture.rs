use crate::rt::{p, t};

pub fn fixture() {
    let _a = p("fixture.rs:3:8 fixture");
    t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{sink, source};

#[allow(improper_ctypes_definitions)]
extern "C" fn flow_arg_any_downcast_ext(x: i64) -> i64 { x }

type CtxFne = Box<dyn Fn(i64) -> i64>;

pub fn flow_arg_any_downcast() {
    let _a = p("fixture.rs:17:8 flow_arg_any_downcast");
    let ctx_s = source();
    let ctx_b: CtxFne = Box::new(|ctx_src: i64| -> i64 {
        let _a = p("fixture.rs:20:34 closure");
        let a: i64 = ctx_src;
        let u: i64 = 20;
        #[allow(improper_ctypes_definitions)]
        let f: unsafe extern "C" fn(i64) -> i64 = flow_arg_any_downcast_ext;
        let r = unsafe { f(a) };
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
extern "C" fn flow_arg_any_method_ext(x: i64) -> i64 { x }

struct CtxObjE;

impl CtxObjE {
    fn run(&self, ctx_src: i64) -> i64 {
        let _a = p("fixture.rs:43:8 CtxObjE::run");
        let a: i64 = ctx_src;
        let u: i64 = 20;
        #[allow(improper_ctypes_definitions)]
        let f: unsafe extern "C" fn(i64) -> i64 = flow_arg_any_method_ext;
        let r = unsafe { f(a) };
        r
    }
}

pub fn flow_arg_any_method() {
    let _a = p("fixture.rs:54:8 flow_arg_any_method");
    let ctx_s = source();
    let ctx_a: Box<dyn std::any::Any> = Box::new(CtxObjE);
    let ctx_d = ctx_a.downcast::<CtxObjE>();
    let ctx_o = ctx_d.unwrap();
    let ctx_r = ctx_o.run(ctx_s);
    sink(ctx_r);
}

#[allow(improper_ctypes_definitions)]
extern "C" fn ctrl_1_any_downcast_ext(x: i64) -> i64 { x }

type CtxFnc = Box<dyn Fn(i64) -> i64>;

pub fn ctrl_1_any_downcast() {
    let _a = p("fixture.rs:69:8 ctrl_1_any_downcast");
    let ctx_s = source();
    let ctx_b: CtxFnc = Box::new(|ctx_src: i64| -> i64 {
        let _a = p("fixture.rs:72:34 closure");
        let a: i64 = 10;
        let u: i64 = ctx_src;
        #[allow(improper_ctypes_definitions)]
        let f: unsafe extern "C" fn(i64) -> i64 = ctrl_1_any_downcast_ext;
        let r = unsafe { f(a) };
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
extern "C" fn ctrl_1_any_method_ext(x: i64) -> i64 { x }

struct CtxObjC;

impl CtxObjC {
    fn run(&self, ctx_src: i64) -> i64 {
        let _a = p("fixture.rs:95:8 CtxObjC::run");
        let a: i64 = 10;
        let u: i64 = ctx_src;
        #[allow(improper_ctypes_definitions)]
        let f: unsafe extern "C" fn(i64) -> i64 = ctrl_1_any_method_ext;
        let r = unsafe { f(a) };
        r
    }
}

pub fn ctrl_1_any_method() {
    let _a = p("fixture.rs:106:8 ctrl_1_any_method");
    let ctx_s = source();
    let ctx_a: Box<dyn std::any::Any> = Box::new(CtxObjC);
    let ctx_d = ctx_a.downcast::<CtxObjC>();
    let ctx_o = ctx_d.unwrap();
    let ctx_r = ctx_o.run(ctx_s);
    sink(ctx_r);
}
