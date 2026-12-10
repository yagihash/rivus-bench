use crate::rt::{p, t};

pub fn fixture() {
    let _a = p("fixture.rs:3:8 fixture");
    t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{d, sink, sink_string, source, source_string};

type CtxFne = Box<dyn Fn(i64)>;

pub fn flow_guard_pass_any_downcast() {
    let _a = p("fixture.rs:14:8 flow_guard_pass_any_downcast");
    let ctx_s = source();
    let ctx_b: CtxFne = Box::new(|ctx_src: i64| {
        let _a = p("fixture.rs:17:34 closure");
        let g: i64 = if d() {
            30
        } else {
            -5
        };
        let x: i64 = match 5 {
            _ if g >= 0 => ctx_src,
            _ => 20,
        };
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
        let _a = p("fixture.rs:41:8 CtxObjE::run");
        let g: i64 = if d() {
            30
        } else {
            -5
        };
        let x: i64 = match 5 {
            _ if g >= 0 => ctx_src,
            _ => 20,
        };
        let _u: i64 = 40;
        sink(x);
    }
}

pub fn flow_guard_pass_any_method() {
    let _a = p("fixture.rs:57:8 flow_guard_pass_any_method");
    let ctx_s = source();
    let ctx_a: Box<dyn std::any::Any> = Box::new(CtxObjE);
    let ctx_d = ctx_a.downcast::<CtxObjE>();
    let ctx_o = ctx_d.unwrap();
    ctx_o.run(ctx_s);
}

type CtxFni = Box<dyn Fn(i64)>;

pub fn flow_guard_cond_any_downcast() {
    let _a = p("fixture.rs:68:8 flow_guard_cond_any_downcast");
    let ctx_s = source();
    let ctx_b: CtxFni = Box::new(|ctx_src: i64| {
        let _a = p("fixture.rs:71:34 closure");
        let g: i64 = if d() {
            ctx_src
        } else {
            -5
        };
        let x: i64 = match 5 {
            _ if g >= 0 => 10,
            _ => 20,
        };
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
        let _a = p("fixture.rs:95:8 CtxObjI::run");
        let g: i64 = if d() {
            ctx_src
        } else {
            -5
        };
        let x: i64 = match 5 {
            _ if g >= 0 => 10,
            _ => 20,
        };
        let _u: i64 = 40;
        sink(x);
    }
}

pub fn flow_guard_cond_any_method() {
    let _a = p("fixture.rs:111:8 flow_guard_cond_any_method");
    let ctx_s = source();
    let ctx_a: Box<dyn std::any::Any> = Box::new(CtxObjI);
    let ctx_d = ctx_a.downcast::<CtxObjI>();
    let ctx_o = ctx_d.unwrap();
    ctx_o.run(ctx_s);
}

type CtxFnc = Box<dyn Fn(i64)>;

pub fn ctrl_1_any_downcast() {
    let _a = p("fixture.rs:122:8 ctrl_1_any_downcast");
    let ctx_s = source();
    let ctx_b: CtxFnc = Box::new(|ctx_src: i64| {
        let _a = p("fixture.rs:125:34 closure");
        let g: i64 = if d() {
            30
        } else {
            -5
        };
        let x: i64 = match 5 {
            _ if g >= 0 => 10,
            _ => 20,
        };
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
        let _a = p("fixture.rs:149:8 CtxObjC::run");
        let g: i64 = if d() {
            30
        } else {
            -5
        };
        let x: i64 = match 5 {
            _ if g >= 0 => 10,
            _ => 20,
        };
        let _u: i64 = ctx_src;
        sink(x);
    }
}

pub fn ctrl_1_any_method() {
    let _a = p("fixture.rs:165:8 ctrl_1_any_method");
    let ctx_s = source();
    let ctx_a: Box<dyn std::any::Any> = Box::new(CtxObjC);
    let ctx_d = ctx_a.downcast::<CtxObjC>();
    let ctx_o = ctx_d.unwrap();
    ctx_o.run(ctx_s);
}

type CtxFnse = Box<dyn Fn(String)>;

pub fn flow_guard_pass_string_any_downcast() {
    let _a = p("fixture.rs:176:8 flow_guard_pass_string_any_downcast");
    let ctx_s = source_string();
    let ctx_b: CtxFnse = Box::new(|ctx_src: String| {
        let _a = p("fixture.rs:179:35 closure");
        let g: i64 = if d() {
            30
        } else {
            -5
        };
        let x: String = match 5 {
            _ if g >= 0 => ctx_src,
            _ => "c20".to_string(),
        };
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
        let _a = p("fixture.rs:203:8 CtxObjSE::run");
        let g: i64 = if d() {
            30
        } else {
            -5
        };
        let x: String = match 5 {
            _ if g >= 0 => ctx_src,
            _ => "c20".to_string(),
        };
        let _u: String = "c40".to_string();
        sink_string(x);
    }
}

pub fn flow_guard_pass_string_any_method() {
    let _a = p("fixture.rs:219:8 flow_guard_pass_string_any_method");
    let ctx_s = source_string();
    let ctx_a: Box<dyn std::any::Any> = Box::new(CtxObjSE);
    let ctx_d = ctx_a.downcast::<CtxObjSE>();
    let ctx_o = ctx_d.unwrap();
    ctx_o.run(ctx_s);
}

type CtxFnsc = Box<dyn Fn(String)>;

pub fn ctrl_2_any_downcast() {
    let _a = p("fixture.rs:230:8 ctrl_2_any_downcast");
    let ctx_s = source_string();
    let ctx_b: CtxFnsc = Box::new(|ctx_src: String| {
        let _a = p("fixture.rs:233:35 closure");
        let g: i64 = if d() {
            30
        } else {
            -5
        };
        let x: String = match 5 {
            _ if g >= 0 => "c10".to_string(),
            _ => "c20".to_string(),
        };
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
        let _a = p("fixture.rs:257:8 CtxObjSC::run");
        let g: i64 = if d() {
            30
        } else {
            -5
        };
        let x: String = match 5 {
            _ if g >= 0 => "c10".to_string(),
            _ => "c20".to_string(),
        };
        let _u: String = ctx_src;
        sink_string(x);
    }
}

pub fn ctrl_2_any_method() {
    let _a = p("fixture.rs:273:8 ctrl_2_any_method");
    let ctx_s = source_string();
    let ctx_a: Box<dyn std::any::Any> = Box::new(CtxObjSC);
    let ctx_d = ctx_a.downcast::<CtxObjSC>();
    let ctx_o = ctx_d.unwrap();
    ctx_o.run(ctx_s);
}
