use crate::rt::{p, t};

pub fn fixture() {
    let _a = p("fixture.rs:3:8 fixture");
    t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{d, sink, sink_string, source, source_string};

type CtxFne = Box<dyn Fn(i64)>;

pub fn flow_init_then_any_downcast() {
    let _a = p("fixture.rs:14:8 flow_init_then_any_downcast");
    let ctx_s = source();
    let ctx_b: CtxFne = Box::new(|ctx_src: i64| {
        let _a = p("fixture.rs:17:34 closure");
        let x: i64;
        if d() || 30 < 0 {
            x = ctx_src;
        } else {
            x = 20;
        }
        let _u: i64 = 40;
        sink(x);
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
        let _a = p("fixture.rs:38:8 CtxObjE::run");
        let x: i64;
        if d() || 30 < 0 {
            x = ctx_src;
        } else {
            x = 20;
        }
        let _u: i64 = 40;
        sink(x);
    }
}

pub fn flow_init_then_any_method() {
    let _a = p("fixture.rs:51:8 flow_init_then_any_method");
    let ctx_s = source();
    let ctx_a: Box<dyn std::any::Any> = Box::new(CtxObjE);
    let ctx_d = ctx_a.downcast::<CtxObjE>();
    let ctx_o = ctx_d.unwrap();
    ctx_o.run(ctx_s);
}

type CtxFni = Box<dyn Fn(i64)>;

pub fn flow_init_cond_any_downcast() {
    let _a = p("fixture.rs:62:8 flow_init_cond_any_downcast");
    let ctx_s = source();
    let ctx_b: CtxFni = Box::new(|ctx_src: i64| {
        let _a = p("fixture.rs:65:34 closure");
        let x: i64;
        if d() || ctx_src < 0 {
            x = 10;
        } else {
            x = 20;
        }
        let _u: i64 = 40;
        sink(x);
    });
    let ctx_a: Box<dyn std::any::Any> = Box::new(ctx_b);
    let ctx_d = ctx_a.downcast_ref::<CtxFni>();
    let ctx_f: &Box<dyn Fn(i64)> =
        ctx_d.unwrap();
    ctx_f(ctx_s);
}

struct CtxObjI;

impl CtxObjI {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:86:8 CtxObjI::run");
        let x: i64;
        if d() || ctx_src < 0 {
            x = 10;
        } else {
            x = 20;
        }
        let _u: i64 = 40;
        sink(x);
    }
}

pub fn flow_init_cond_any_method() {
    let _a = p("fixture.rs:99:8 flow_init_cond_any_method");
    let ctx_s = source();
    let ctx_a: Box<dyn std::any::Any> = Box::new(CtxObjI);
    let ctx_d = ctx_a.downcast::<CtxObjI>();
    let ctx_o = ctx_d.unwrap();
    ctx_o.run(ctx_s);
}

type CtxFnc = Box<dyn Fn(i64)>;

pub fn ctrl_1_any_downcast() {
    let _a = p("fixture.rs:110:8 ctrl_1_any_downcast");
    let ctx_s = source();
    let ctx_b: CtxFnc = Box::new(|ctx_src: i64| {
        let _a = p("fixture.rs:113:34 closure");
        let x: i64;
        if d() || 30 < 0 {
            x = 10;
        } else {
            x = 20;
        }
        let _u: i64 = ctx_src;
        sink(x);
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
        let _a = p("fixture.rs:134:8 CtxObjC::run");
        let x: i64;
        if d() || 30 < 0 {
            x = 10;
        } else {
            x = 20;
        }
        let _u: i64 = ctx_src;
        sink(x);
    }
}

pub fn ctrl_1_any_method() {
    let _a = p("fixture.rs:147:8 ctrl_1_any_method");
    let ctx_s = source();
    let ctx_a: Box<dyn std::any::Any> = Box::new(CtxObjC);
    let ctx_d = ctx_a.downcast::<CtxObjC>();
    let ctx_o = ctx_d.unwrap();
    ctx_o.run(ctx_s);
}

type CtxFnse = Box<dyn Fn(String)>;

pub fn flow_init_then_string_any_downcast() {
    let _a = p("fixture.rs:158:8 flow_init_then_string_any_downcast");
    let ctx_s = source_string();
    let ctx_b: CtxFnse = Box::new(|ctx_src: String| {
        let _a = p("fixture.rs:161:35 closure");
        let x: String;
        if d() || 30 < 0 {
            x = ctx_src;
        } else {
            x = "c20".to_string();
        }
        let _u: String = "c40".to_string();
        sink_string(x);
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
        let _a = p("fixture.rs:182:8 CtxObjSE::run");
        let x: String;
        if d() || 30 < 0 {
            x = ctx_src;
        } else {
            x = "c20".to_string();
        }
        let _u: String = "c40".to_string();
        sink_string(x);
    }
}

pub fn flow_init_then_string_any_method() {
    let _a = p("fixture.rs:195:8 flow_init_then_string_any_method");
    let ctx_s = source_string();
    let ctx_a: Box<dyn std::any::Any> = Box::new(CtxObjSE);
    let ctx_d = ctx_a.downcast::<CtxObjSE>();
    let ctx_o = ctx_d.unwrap();
    ctx_o.run(ctx_s);
}

type CtxFnsc = Box<dyn Fn(String)>;

pub fn ctrl_2_any_downcast() {
    let _a = p("fixture.rs:206:8 ctrl_2_any_downcast");
    let ctx_s = source_string();
    let ctx_b: CtxFnsc = Box::new(|ctx_src: String| {
        let _a = p("fixture.rs:209:35 closure");
        let x: String;
        if d() || 30 < 0 {
            x = "c10".to_string();
        } else {
            x = "c20".to_string();
        }
        let _u: String = ctx_src;
        sink_string(x);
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
        let _a = p("fixture.rs:230:8 CtxObjSC::run");
        let x: String;
        if d() || 30 < 0 {
            x = "c10".to_string();
        } else {
            x = "c20".to_string();
        }
        let _u: String = ctx_src;
        sink_string(x);
    }
}

pub fn ctrl_2_any_method() {
    let _a = p("fixture.rs:243:8 ctrl_2_any_method");
    let ctx_s = source_string();
    let ctx_a: Box<dyn std::any::Any> = Box::new(CtxObjSC);
    let ctx_d = ctx_a.downcast::<CtxObjSC>();
    let ctx_o = ctx_d.unwrap();
    ctx_o.run(ctx_s);
}
