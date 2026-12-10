use crate::rt::{p, t};

pub fn fixture() {
    let _a = p("fixture.rs:3:8 fixture");
    t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{d, sink, sink_string, source, source_string};

type CtxFne = Box<dyn Fn(i64)>;

pub fn flow_read_any_downcast() {
    let _a = p("fixture.rs:14:8 flow_read_any_downcast");
    let ctx_s = source();
    let ctx_b: CtxFne = Box::new(|ctx_src: i64| {
        let _a = p("fixture.rs:17:34 closure");
        let a: i64 = ctx_src;
        let b: i64 = 20;
        let c: i64 = 30;
        let mut t = (a, b);
        t.1 = c;
        sink(if crate::rt::d() { t.0 } else { t.1 });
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
        let _a = p("fixture.rs:36:8 CtxObjE::run");
        let a: i64 = ctx_src;
        let b: i64 = 20;
        let c: i64 = 30;
        let mut t = (a, b);
        t.1 = c;
        sink(if crate::rt::d() { t.0 } else { t.1 });
    }
}

pub fn flow_read_any_method() {
    let _a = p("fixture.rs:47:8 flow_read_any_method");
    let ctx_s = source();
    let ctx_a: Box<dyn std::any::Any> = Box::new(CtxObjE);
    let ctx_d = ctx_a.downcast::<CtxObjE>();
    let ctx_o = ctx_d.unwrap();
    ctx_o.run(ctx_s);
}

type CtxFnc = Box<dyn Fn(i64)>;

pub fn ctrl_1_any_downcast() {
    let _a = p("fixture.rs:58:8 ctrl_1_any_downcast");
    let ctx_s = source();
    let ctx_b: CtxFnc = Box::new(|ctx_src: i64| {
        let _a = p("fixture.rs:61:34 closure");
        let a: i64 = 10;
        let b: i64 = ctx_src;
        let c: i64 = 30;
        let mut t = (a, b);
        t.1 = c;
        sink(if crate::rt::d() { t.0 } else { t.1 });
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
        let _a = p("fixture.rs:80:8 CtxObjC::run");
        let a: i64 = 10;
        let b: i64 = ctx_src;
        let c: i64 = 30;
        let mut t = (a, b);
        t.1 = c;
        sink(if crate::rt::d() { t.0 } else { t.1 });
    }
}

pub fn ctrl_1_any_method() {
    let _a = p("fixture.rs:91:8 ctrl_1_any_method");
    let ctx_s = source();
    let ctx_a: Box<dyn std::any::Any> = Box::new(CtxObjC);
    let ctx_d = ctx_a.downcast::<CtxObjC>();
    let ctx_o = ctx_d.unwrap();
    ctx_o.run(ctx_s);
}

type CtxFnse = Box<dyn Fn(String)>;

pub fn flow_read_string_any_downcast() {
    let _a = p("fixture.rs:102:8 flow_read_string_any_downcast");
    let ctx_s = source_string();
    let ctx_b: CtxFnse = Box::new(|ctx_src: String| {
        let _a = p("fixture.rs:105:35 closure");
        let a: String = ctx_src;
        let b: String = "c20".to_string();
        let c: String = "c30".to_string();
        let mut t = (a, b);
        t.1 = c;
        sink_string(if crate::rt::d() { t.0 } else { t.1 });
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
        let _a = p("fixture.rs:124:8 CtxObjSE::run");
        let a: String = ctx_src;
        let b: String = "c20".to_string();
        let c: String = "c30".to_string();
        let mut t = (a, b);
        t.1 = c;
        sink_string(if crate::rt::d() { t.0 } else { t.1 });
    }
}

pub fn flow_read_string_any_method() {
    let _a = p("fixture.rs:135:8 flow_read_string_any_method");
    let ctx_s = source_string();
    let ctx_a: Box<dyn std::any::Any> = Box::new(CtxObjSE);
    let ctx_d = ctx_a.downcast::<CtxObjSE>();
    let ctx_o = ctx_d.unwrap();
    ctx_o.run(ctx_s);
}

type CtxFnsc = Box<dyn Fn(String)>;

pub fn ctrl_2_any_downcast() {
    let _a = p("fixture.rs:146:8 ctrl_2_any_downcast");
    let ctx_s = source_string();
    let ctx_b: CtxFnsc = Box::new(|ctx_src: String| {
        let _a = p("fixture.rs:149:35 closure");
        let a: String = "c10".to_string();
        let b: String = ctx_src;
        let c: String = "c30".to_string();
        let mut t = (a, b);
        t.1 = c;
        sink_string(if crate::rt::d() { t.0 } else { t.1 });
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
        let _a = p("fixture.rs:168:8 CtxObjSC::run");
        let a: String = "c10".to_string();
        let b: String = ctx_src;
        let c: String = "c30".to_string();
        let mut t = (a, b);
        t.1 = c;
        sink_string(if crate::rt::d() { t.0 } else { t.1 });
    }
}

pub fn ctrl_2_any_method() {
    let _a = p("fixture.rs:179:8 ctrl_2_any_method");
    let ctx_s = source_string();
    let ctx_a: Box<dyn std::any::Any> = Box::new(CtxObjSC);
    let ctx_d = ctx_a.downcast::<CtxObjSC>();
    let ctx_o = ctx_d.unwrap();
    ctx_o.run(ctx_s);
}
