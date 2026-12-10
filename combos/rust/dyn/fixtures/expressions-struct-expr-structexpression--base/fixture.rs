use crate::rt::{p, t};

pub fn fixture() {
    let _a = p("fixture.rs:3:8 fixture");
    t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{d, sink, sink_string, source, source_string};

type CtxFne = Box<dyn Fn(i64)>;

pub fn flow_written_any_downcast() {
    let _a = p("fixture.rs:14:8 flow_written_any_downcast");
    let ctx_s = source();
    let ctx_b: CtxFne = Box::new(|ctx_src: i64| {
        let _a = p("fixture.rs:17:34 closure");
        struct OvS<T> {
            f: T,
            g: T,
        }
        let a: i64 = 10;
        let b: i64 = 20;
        let c: i64 = ctx_src;
        let base = OvS { f: a, g: b };
        let s = OvS { f: c, ..base };
        sink(if crate::rt::d() { s.f } else { s.g });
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
        let _a = p("fixture.rs:40:8 CtxObjE::run");
        struct OvS<T> {
            f: T,
            g: T,
        }
        let a: i64 = 10;
        let b: i64 = 20;
        let c: i64 = ctx_src;
        let base = OvS { f: a, g: b };
        let s = OvS { f: c, ..base };
        sink(if crate::rt::d() { s.f } else { s.g });
    }
}

pub fn flow_written_any_method() {
    let _a = p("fixture.rs:55:8 flow_written_any_method");
    let ctx_s = source();
    let ctx_a: Box<dyn std::any::Any> = Box::new(CtxObjE);
    let ctx_d = ctx_a.downcast::<CtxObjE>();
    let ctx_o = ctx_d.unwrap();
    ctx_o.run(ctx_s);
}

type CtxFnc = Box<dyn Fn(i64)>;

pub fn ctrl_1_any_downcast() {
    let _a = p("fixture.rs:66:8 ctrl_1_any_downcast");
    let ctx_s = source();
    let ctx_b: CtxFnc = Box::new(|ctx_src: i64| {
        let _a = p("fixture.rs:69:34 closure");
        struct OvS<T> {
            f: T,
            g: T,
        }
        let a: i64 = ctx_src;
        let b: i64 = 20;
        let c: i64 = 30;
        let base = OvS { f: a, g: b };
        let s = OvS { f: c, ..base };
        sink(if crate::rt::d() { s.f } else { s.g });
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
        let _a = p("fixture.rs:92:8 CtxObjC::run");
        struct OvS<T> {
            f: T,
            g: T,
        }
        let a: i64 = ctx_src;
        let b: i64 = 20;
        let c: i64 = 30;
        let base = OvS { f: a, g: b };
        let s = OvS { f: c, ..base };
        sink(if crate::rt::d() { s.f } else { s.g });
    }
}

pub fn ctrl_1_any_method() {
    let _a = p("fixture.rs:107:8 ctrl_1_any_method");
    let ctx_s = source();
    let ctx_a: Box<dyn std::any::Any> = Box::new(CtxObjC);
    let ctx_d = ctx_a.downcast::<CtxObjC>();
    let ctx_o = ctx_d.unwrap();
    ctx_o.run(ctx_s);
}

type CtxFnse = Box<dyn Fn(String)>;

pub fn flow_written_string_any_downcast() {
    let _a = p("fixture.rs:118:8 flow_written_string_any_downcast");
    let ctx_s = source_string();
    let ctx_b: CtxFnse = Box::new(|ctx_src: String| {
        let _a = p("fixture.rs:121:35 closure");
        struct OvS<T> {
            f: T,
            g: T,
        }
        let a: String = "c10".to_string();
        let b: String = "c20".to_string();
        let c: String = ctx_src;
        let base = OvS { f: a, g: b };
        let s = OvS { f: c, ..base };
        sink_string(if crate::rt::d() { s.f } else { s.g });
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
        let _a = p("fixture.rs:144:8 CtxObjSE::run");
        struct OvS<T> {
            f: T,
            g: T,
        }
        let a: String = "c10".to_string();
        let b: String = "c20".to_string();
        let c: String = ctx_src;
        let base = OvS { f: a, g: b };
        let s = OvS { f: c, ..base };
        sink_string(if crate::rt::d() { s.f } else { s.g });
    }
}

pub fn flow_written_string_any_method() {
    let _a = p("fixture.rs:159:8 flow_written_string_any_method");
    let ctx_s = source_string();
    let ctx_a: Box<dyn std::any::Any> = Box::new(CtxObjSE);
    let ctx_d = ctx_a.downcast::<CtxObjSE>();
    let ctx_o = ctx_d.unwrap();
    ctx_o.run(ctx_s);
}

type CtxFnsc = Box<dyn Fn(String)>;

pub fn ctrl_2_any_downcast() {
    let _a = p("fixture.rs:170:8 ctrl_2_any_downcast");
    let ctx_s = source_string();
    let ctx_b: CtxFnsc = Box::new(|ctx_src: String| {
        let _a = p("fixture.rs:173:35 closure");
        struct OvS<T> {
            f: T,
            g: T,
        }
        let a: String = ctx_src;
        let b: String = "c20".to_string();
        let c: String = "c30".to_string();
        let base = OvS { f: a, g: b };
        let s = OvS { f: c, ..base };
        sink_string(if crate::rt::d() { s.f } else { s.g });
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
        let _a = p("fixture.rs:196:8 CtxObjSC::run");
        struct OvS<T> {
            f: T,
            g: T,
        }
        let a: String = ctx_src;
        let b: String = "c20".to_string();
        let c: String = "c30".to_string();
        let base = OvS { f: a, g: b };
        let s = OvS { f: c, ..base };
        sink_string(if crate::rt::d() { s.f } else { s.g });
    }
}

pub fn ctrl_2_any_method() {
    let _a = p("fixture.rs:211:8 ctrl_2_any_method");
    let ctx_s = source_string();
    let ctx_a: Box<dyn std::any::Any> = Box::new(CtxObjSC);
    let ctx_d = ctx_a.downcast::<CtxObjSC>();
    let ctx_o = ctx_d.unwrap();
    ctx_o.run(ctx_s);
}
