use crate::rt::{p, t};

pub fn fixture() {
    let _a = p("fixture.rs:3:8 fixture");
    t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{sink, source};

type CtxFne = Box<dyn Fn(i64) -> i64>;

pub fn flow_write_read_any_downcast() {
    let _a = p("fixture.rs:14:8 flow_write_read_any_downcast");
    let ctx_s = source();
    let ctx_b: CtxFne = Box::new(|ctx_src: i64| -> i64 {
        let _a = p("fixture.rs:17:34 closure");
        static mut FL_S: i64 = 0;
        let a: i64 = ctx_src;
        let u: i64 = 20;
        unsafe {
            FL_S = a;
        }
        let p = std::ptr::addr_of!(FL_S);
        let r = unsafe { (*p).clone() };
        r
    });
    let ctx_a: Box<dyn std::any::Any> = Box::new(ctx_b);
    let ctx_d = ctx_a.downcast_ref::<CtxFne>();
    let ctx_f: &Box<dyn Fn(i64) -> i64> =
        ctx_d.unwrap();
    let ctx_r = ctx_f(ctx_s);
    sink(ctx_r);
}

struct CtxObjE;

impl CtxObjE {
    fn run(&self, ctx_src: i64) -> i64 {
        let _a = p("fixture.rs:40:8 CtxObjE::run");
        static mut FL_S: i64 = 0;
        let a: i64 = ctx_src;
        let u: i64 = 20;
        unsafe {
            FL_S = a;
        }
        let p = std::ptr::addr_of!(FL_S);
        let r = unsafe { (*p).clone() };
        r
    }
}

pub fn flow_write_read_any_method() {
    let _a = p("fixture.rs:54:8 flow_write_read_any_method");
    let ctx_s = source();
    let ctx_a: Box<dyn std::any::Any> = Box::new(CtxObjE);
    let ctx_d = ctx_a.downcast::<CtxObjE>();
    let ctx_o = ctx_d.unwrap();
    let ctx_r = ctx_o.run(ctx_s);
    sink(ctx_r);
}

type CtxFnc = Box<dyn Fn(i64) -> i64>;

pub fn ctrl_1_any_downcast() {
    let _a = p("fixture.rs:66:8 ctrl_1_any_downcast");
    let ctx_s = source();
    let ctx_b: CtxFnc = Box::new(|ctx_src: i64| -> i64 {
        let _a = p("fixture.rs:69:34 closure");
        static mut FL_S: i64 = 0;
        let a: i64 = 10;
        let u: i64 = ctx_src;
        unsafe {
            FL_S = a;
        }
        let p = std::ptr::addr_of!(FL_S);
        let r = unsafe { (*p).clone() };
        r
    });
    let ctx_a: Box<dyn std::any::Any> = Box::new(ctx_b);
    let ctx_d = ctx_a.downcast_ref::<CtxFnc>();
    let ctx_f: &Box<dyn Fn(i64) -> i64> =
        ctx_d.unwrap();
    let ctx_r = ctx_f(ctx_s);
    sink(ctx_r);
}

struct CtxObjC;

impl CtxObjC {
    fn run(&self, ctx_src: i64) -> i64 {
        let _a = p("fixture.rs:92:8 CtxObjC::run");
        static mut FL_S: i64 = 0;
        let a: i64 = 10;
        let u: i64 = ctx_src;
        unsafe {
            FL_S = a;
        }
        let p = std::ptr::addr_of!(FL_S);
        let r = unsafe { (*p).clone() };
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
