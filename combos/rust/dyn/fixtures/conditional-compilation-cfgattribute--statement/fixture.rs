use crate::rt::{p, t};

pub fn fixture() {
    let _a = p("fixture.rs:3:8 fixture");
    t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{sink, sink_string, source, source_string};

type CtxFne = Box<dyn Fn(i64)>;

pub fn flow_kept_statement_any_downcast() {
    let _a = p("fixture.rs:14:8 flow_kept_statement_any_downcast");
    let ctx_s = source();
    let ctx_b: CtxFne = Box::new(|ctx_src: i64| {
        let _a = p("fixture.rs:17:34 closure");
        #[cfg(any())]
        let v: i64 = 10;
        #[cfg(all())]
        let v: i64 = ctx_src;
        sink(v);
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
        let _a = p("fixture.rs:35:8 CtxObjE::run");
        #[cfg(any())]
        let v: i64 = 10;
        #[cfg(all())]
        let v: i64 = ctx_src;
        sink(v);
    }
}

pub fn flow_kept_statement_any_method() {
    let _a = p("fixture.rs:45:8 flow_kept_statement_any_method");
    let ctx_s = source();
    let ctx_a: Box<dyn std::any::Any> = Box::new(CtxObjE);
    let ctx_d = ctx_a.downcast::<CtxObjE>();
    let ctx_o = ctx_d.unwrap();
    ctx_o.run(ctx_s);
}

type CtxFnc = Box<dyn Fn(i64)>;

pub fn ctrl_1_any_downcast() {
    let _a = p("fixture.rs:56:8 ctrl_1_any_downcast");
    let ctx_s = source();
    let ctx_b: CtxFnc = Box::new(|ctx_src: i64| {
        let _a = p("fixture.rs:59:34 closure");
        #[cfg(any())]
        let v: i64 = ctx_src;
        #[cfg(all())]
        let v: i64 = 20;
        sink(v);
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
        let _a = p("fixture.rs:77:8 CtxObjC::run");
        #[cfg(any())]
        let v: i64 = ctx_src;
        #[cfg(all())]
        let v: i64 = 20;
        sink(v);
    }
}

pub fn ctrl_1_any_method() {
    let _a = p("fixture.rs:87:8 ctrl_1_any_method");
    let ctx_s = source();
    let ctx_a: Box<dyn std::any::Any> = Box::new(CtxObjC);
    let ctx_d = ctx_a.downcast::<CtxObjC>();
    let ctx_o = ctx_d.unwrap();
    ctx_o.run(ctx_s);
}

type CtxFnse = Box<dyn Fn(String)>;

pub fn flow_kept_statement_string_any_downcast() {
    let _a = p("fixture.rs:98:8 flow_kept_statement_string_any_downcast");
    let ctx_s = source_string();
    let ctx_b: CtxFnse = Box::new(|ctx_src: String| {
        let _a = p("fixture.rs:101:35 closure");
        #[cfg(any())]
        let v: String = "c10".to_string();
        #[cfg(all())]
        let v: String = ctx_src;
        sink_string(v);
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
        let _a = p("fixture.rs:119:8 CtxObjSE::run");
        #[cfg(any())]
        let v: String = "c10".to_string();
        #[cfg(all())]
        let v: String = ctx_src;
        sink_string(v);
    }
}

pub fn flow_kept_statement_string_any_method() {
    let _a = p("fixture.rs:129:8 flow_kept_statement_string_any_method");
    let ctx_s = source_string();
    let ctx_a: Box<dyn std::any::Any> = Box::new(CtxObjSE);
    let ctx_d = ctx_a.downcast::<CtxObjSE>();
    let ctx_o = ctx_d.unwrap();
    ctx_o.run(ctx_s);
}

type CtxFnsc = Box<dyn Fn(String)>;

pub fn ctrl_2_any_downcast() {
    let _a = p("fixture.rs:140:8 ctrl_2_any_downcast");
    let ctx_s = source_string();
    let ctx_b: CtxFnsc = Box::new(|ctx_src: String| {
        let _a = p("fixture.rs:143:35 closure");
        #[cfg(any())]
        let v: String = ctx_src;
        #[cfg(all())]
        let v: String = "c20".to_string();
        sink_string(v);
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
        let _a = p("fixture.rs:161:8 CtxObjSC::run");
        #[cfg(any())]
        let v: String = ctx_src;
        #[cfg(all())]
        let v: String = "c20".to_string();
        sink_string(v);
    }
}

pub fn ctrl_2_any_method() {
    let _a = p("fixture.rs:171:8 ctrl_2_any_method");
    let ctx_s = source_string();
    let ctx_a: Box<dyn std::any::Any> = Box::new(CtxObjSC);
    let ctx_d = ctx_a.downcast::<CtxObjSC>();
    let ctx_o = ctx_d.unwrap();
    ctx_o.run(ctx_s);
}
