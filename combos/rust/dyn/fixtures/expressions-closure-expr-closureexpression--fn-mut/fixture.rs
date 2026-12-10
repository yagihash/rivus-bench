use crate::rt::{p, t};

pub fn fixture() {
    let _a = p("fixture.rs:3:8 fixture");
    t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{d, sink, sink_string, source, source_string};

type CtxFne = Box<dyn Fn(i64)>;

pub fn flow_arg_into_capture_any_downcast() {
    let _a = p("fixture.rs:14:8 flow_arg_into_capture_any_downcast");
    let ctx_s = source();
    let ctx_b: CtxFne = Box::new(|ctx_src: i64| {
        let _a = p("fixture.rs:17:34 closure");
        let mut total: i64 = 20;
        let u: i64 = 30;
        let mut bump = |by: i64| {
            let _a = p("fixture.rs:21:24 closure");
            if crate::rt::d() {
                total = by;
            }
        };
        let a: i64 = ctx_src;
        bump(a);
        sink(total);
    });
    let ctx_a: Box<dyn std::any::Any> = Box::new(ctx_b);
    let ctx_d = ctx_a.downcast_ref::<CtxFne>();
    let ctx_f: &Box<dyn Fn(i64)> =
        ctx_d.unwrap();
    ctx_f(ctx_s);
}

struct CtxObjE;

impl CtxObjE {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:41:8 CtxObjE::run");
        let mut total: i64 = 20;
        let u: i64 = 30;
        let mut bump = |by: i64| {
            let _a = p("fixture.rs:45:24 closure");
            if crate::rt::d() {
                total = by;
            }
        };
        let a: i64 = ctx_src;
        bump(a);
        sink(total);
    }
}

pub fn flow_arg_into_capture_any_method() {
    let _a = p("fixture.rs:57:8 flow_arg_into_capture_any_method");
    let ctx_s = source();
    let ctx_a: Box<dyn std::any::Any> = Box::new(CtxObjE);
    let ctx_d = ctx_a.downcast::<CtxObjE>();
    let ctx_o = ctx_d.unwrap();
    ctx_o.run(ctx_s);
}

type CtxFnc = Box<dyn Fn(i64)>;

pub fn ctrl_1_any_downcast() {
    let _a = p("fixture.rs:68:8 ctrl_1_any_downcast");
    let ctx_s = source();
    let ctx_b: CtxFnc = Box::new(|ctx_src: i64| {
        let _a = p("fixture.rs:71:34 closure");
        let mut total: i64 = 20;
        let u: i64 = ctx_src;
        let mut bump = |by: i64| {
            let _a = p("fixture.rs:75:24 closure");
            if crate::rt::d() {
                total = by;
            }
        };
        let a: i64 = 10;
        bump(a);
        sink(total);
    });
    let ctx_a: Box<dyn std::any::Any> = Box::new(ctx_b);
    let ctx_d = ctx_a.downcast_ref::<CtxFnc>();
    let ctx_f: &Box<dyn Fn(i64)> =
        ctx_d.unwrap();
    ctx_f(ctx_s);
}

struct CtxObjC;

impl CtxObjC {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:95:8 CtxObjC::run");
        let mut total: i64 = 20;
        let u: i64 = ctx_src;
        let mut bump = |by: i64| {
            let _a = p("fixture.rs:99:24 closure");
            if crate::rt::d() {
                total = by;
            }
        };
        let a: i64 = 10;
        bump(a);
        sink(total);
    }
}

pub fn ctrl_1_any_method() {
    let _a = p("fixture.rs:111:8 ctrl_1_any_method");
    let ctx_s = source();
    let ctx_a: Box<dyn std::any::Any> = Box::new(CtxObjC);
    let ctx_d = ctx_a.downcast::<CtxObjC>();
    let ctx_o = ctx_d.unwrap();
    ctx_o.run(ctx_s);
}

type CtxFnse = Box<dyn Fn(String)>;

pub fn flow_arg_into_capture_string_any_downcast() {
    let _a = p("fixture.rs:122:8 flow_arg_into_capture_string_any_downcast");
    let ctx_s = source_string();
    let ctx_b: CtxFnse = Box::new(|ctx_src: String| {
        let _a = p("fixture.rs:125:35 closure");
        let mut total: String = "c20".to_string();
        let u: String = "c30".to_string();
        let mut bump = |by: String| {
            let _a = p("fixture.rs:129:24 closure");
            if crate::rt::d() {
                total = by;
            }
        };
        let a: String = ctx_src;
        bump(a);
        sink_string(total);
    });
    let ctx_a: Box<dyn std::any::Any> = Box::new(ctx_b);
    let ctx_d = ctx_a.downcast_ref::<CtxFnse>();
    let ctx_f: &Box<dyn Fn(String)> =
        ctx_d.unwrap();
    ctx_f(ctx_s);
}

struct CtxObjSE;

impl CtxObjSE {
    fn run(&self, ctx_src: String) {
        let _a = p("fixture.rs:149:8 CtxObjSE::run");
        let mut total: String = "c20".to_string();
        let u: String = "c30".to_string();
        let mut bump = |by: String| {
            let _a = p("fixture.rs:153:24 closure");
            if crate::rt::d() {
                total = by;
            }
        };
        let a: String = ctx_src;
        bump(a);
        sink_string(total);
    }
}

pub fn flow_arg_into_capture_string_any_method() {
    let _a = p("fixture.rs:165:8 flow_arg_into_capture_string_any_method");
    let ctx_s = source_string();
    let ctx_a: Box<dyn std::any::Any> = Box::new(CtxObjSE);
    let ctx_d = ctx_a.downcast::<CtxObjSE>();
    let ctx_o = ctx_d.unwrap();
    ctx_o.run(ctx_s);
}

type CtxFnsc = Box<dyn Fn(String)>;

pub fn ctrl_2_any_downcast() {
    let _a = p("fixture.rs:176:8 ctrl_2_any_downcast");
    let ctx_s = source_string();
    let ctx_b: CtxFnsc = Box::new(|ctx_src: String| {
        let _a = p("fixture.rs:179:35 closure");
        let mut total: String = "c20".to_string();
        let u: String = ctx_src;
        let mut bump = |by: String| {
            let _a = p("fixture.rs:183:24 closure");
            if crate::rt::d() {
                total = by;
            }
        };
        let a: String = "c10".to_string();
        bump(a);
        sink_string(total);
    });
    let ctx_a: Box<dyn std::any::Any> = Box::new(ctx_b);
    let ctx_d = ctx_a.downcast_ref::<CtxFnsc>();
    let ctx_f: &Box<dyn Fn(String)> =
        ctx_d.unwrap();
    ctx_f(ctx_s);
}

struct CtxObjSC;

impl CtxObjSC {
    fn run(&self, ctx_src: String) {
        let _a = p("fixture.rs:203:8 CtxObjSC::run");
        let mut total: String = "c20".to_string();
        let u: String = ctx_src;
        let mut bump = |by: String| {
            let _a = p("fixture.rs:207:24 closure");
            if crate::rt::d() {
                total = by;
            }
        };
        let a: String = "c10".to_string();
        bump(a);
        sink_string(total);
    }
}

pub fn ctrl_2_any_method() {
    let _a = p("fixture.rs:219:8 ctrl_2_any_method");
    let ctx_s = source_string();
    let ctx_a: Box<dyn std::any::Any> = Box::new(CtxObjSC);
    let ctx_d = ctx_a.downcast::<CtxObjSC>();
    let ctx_o = ctx_d.unwrap();
    ctx_o.run(ctx_s);
}
