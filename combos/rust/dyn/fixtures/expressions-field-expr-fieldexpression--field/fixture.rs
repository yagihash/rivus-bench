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
        struct OvS<T> {
            f: T,
            g: T,
        }
        let a = ctx_src;
        let b = 20;
        let mut s = OvS { f: a, g: b };
        s.g = 30;
        let f = s.f.clone();
        let g = s.g.clone();
        let r = if crate::rt::d() { f } else { g };
        sink(r);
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
        let _a = p("fixture.rs:42:8 CtxObjE::run");
        struct OvS<T> {
            f: T,
            g: T,
        }
        let a = ctx_src;
        let b = 20;
        let mut s = OvS { f: a, g: b };
        s.g = 30;
        let f = s.f.clone();
        let g = s.g.clone();
        let r = if crate::rt::d() { f } else { g };
        sink(r);
    }
}

pub fn flow_read_any_method() {
    let _a = p("fixture.rs:59:8 flow_read_any_method");
    let ctx_s = source();
    let ctx_a: Box<dyn std::any::Any> = Box::new(CtxObjE);
    let ctx_d = ctx_a.downcast::<CtxObjE>();
    let ctx_o = ctx_d.unwrap();
    ctx_o.run(ctx_s);
}

type CtxFnc = Box<dyn Fn(i64)>;

pub fn ctrl_1_any_downcast() {
    let _a = p("fixture.rs:70:8 ctrl_1_any_downcast");
    let ctx_s = source();
    let ctx_b: CtxFnc = Box::new(|ctx_src: i64| {
        let _a = p("fixture.rs:73:34 closure");
        struct OvS<T> {
            f: T,
            g: T,
        }
        let a = 10;
        let b = ctx_src;
        let mut s = OvS { f: a, g: b };
        s.g = 30;
        let f = s.f.clone();
        let g = s.g.clone();
        let r = if crate::rt::d() { f } else { g };
        sink(r);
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
        let _a = p("fixture.rs:98:8 CtxObjC::run");
        struct OvS<T> {
            f: T,
            g: T,
        }
        let a = 10;
        let b = ctx_src;
        let mut s = OvS { f: a, g: b };
        s.g = 30;
        let f = s.f.clone();
        let g = s.g.clone();
        let r = if crate::rt::d() { f } else { g };
        sink(r);
    }
}

pub fn ctrl_1_any_method() {
    let _a = p("fixture.rs:115:8 ctrl_1_any_method");
    let ctx_s = source();
    let ctx_a: Box<dyn std::any::Any> = Box::new(CtxObjC);
    let ctx_d = ctx_a.downcast::<CtxObjC>();
    let ctx_o = ctx_d.unwrap();
    ctx_o.run(ctx_s);
}

type CtxFnse = Box<dyn Fn(String)>;

pub fn flow_read_string_any_downcast() {
    let _a = p("fixture.rs:126:8 flow_read_string_any_downcast");
    let ctx_s = source_string();
    let ctx_b: CtxFnse = Box::new(|ctx_src: String| {
        let _a = p("fixture.rs:129:35 closure");
        struct OvS<T> {
            f: T,
            g: T,
        }
        let a = ctx_src;
        let b = "c20".to_string();
        let mut s = OvS { f: a, g: b };
        s.g = "c30".to_string();
        let f = s.f.clone();
        let g = s.g.clone();
        let r = if crate::rt::d() { f } else { g };
        sink_string(r);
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
        let _a = p("fixture.rs:154:8 CtxObjSE::run");
        struct OvS<T> {
            f: T,
            g: T,
        }
        let a = ctx_src;
        let b = "c20".to_string();
        let mut s = OvS { f: a, g: b };
        s.g = "c30".to_string();
        let f = s.f.clone();
        let g = s.g.clone();
        let r = if crate::rt::d() { f } else { g };
        sink_string(r);
    }
}

pub fn flow_read_string_any_method() {
    let _a = p("fixture.rs:171:8 flow_read_string_any_method");
    let ctx_s = source_string();
    let ctx_a: Box<dyn std::any::Any> = Box::new(CtxObjSE);
    let ctx_d = ctx_a.downcast::<CtxObjSE>();
    let ctx_o = ctx_d.unwrap();
    ctx_o.run(ctx_s);
}

type CtxFnsc = Box<dyn Fn(String)>;

pub fn ctrl_2_any_downcast() {
    let _a = p("fixture.rs:182:8 ctrl_2_any_downcast");
    let ctx_s = source_string();
    let ctx_b: CtxFnsc = Box::new(|ctx_src: String| {
        let _a = p("fixture.rs:185:35 closure");
        struct OvS<T> {
            f: T,
            g: T,
        }
        let a = "c10".to_string();
        let b = ctx_src;
        let mut s = OvS { f: a, g: b };
        s.g = "c30".to_string();
        let f = s.f.clone();
        let g = s.g.clone();
        let r = if crate::rt::d() { f } else { g };
        sink_string(r);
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
        let _a = p("fixture.rs:210:8 CtxObjSC::run");
        struct OvS<T> {
            f: T,
            g: T,
        }
        let a = "c10".to_string();
        let b = ctx_src;
        let mut s = OvS { f: a, g: b };
        s.g = "c30".to_string();
        let f = s.f.clone();
        let g = s.g.clone();
        let r = if crate::rt::d() { f } else { g };
        sink_string(r);
    }
}

pub fn ctrl_2_any_method() {
    let _a = p("fixture.rs:227:8 ctrl_2_any_method");
    let ctx_s = source_string();
    let ctx_a: Box<dyn std::any::Any> = Box::new(CtxObjSC);
    let ctx_d = ctx_a.downcast::<CtxObjSC>();
    let ctx_o = ctx_d.unwrap();
    ctx_o.run(ctx_s);
}
