use crate::rt::{p, t};

pub fn fixture() {
    let _a = p("fixture.rs:3:8 fixture");
    t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{d, sink, sink_string, source, source_string};

type CtxFne = Box<dyn Fn(i64)>;

pub fn flow_value_break_any_downcast() {
    let _a = p("fixture.rs:14:8 flow_value_break_any_downcast");
    let ctx_s = source();
    let ctx_b: CtxFne = Box::new(|ctx_src: i64| {
        let _a = p("fixture.rs:17:34 closure");
        let k: bool = d() || 30 < 0;
        let _u: i64 = 40;
        let x: i64 = 'b: {
            if k {
                break 'b ctx_src;
            }
            20
        };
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
        let _a = p("fixture.rs:39:8 CtxObjE::run");
        let k: bool = d() || 30 < 0;
        let _u: i64 = 40;
        let x: i64 = 'b: {
            if k {
                break 'b ctx_src;
            }
            20
        };
        sink(x);
    }
}

pub fn flow_value_break_any_method() {
    let _a = p("fixture.rs:53:8 flow_value_break_any_method");
    let ctx_s = source();
    let ctx_a: Box<dyn std::any::Any> = Box::new(CtxObjE);
    let ctx_d = ctx_a.downcast::<CtxObjE>();
    let ctx_o = ctx_d.unwrap();
    ctx_o.run(ctx_s);
}

type CtxFni = Box<dyn Fn(i64)>;

pub fn flow_value_cond_any_downcast() {
    let _a = p("fixture.rs:64:8 flow_value_cond_any_downcast");
    let ctx_s = source();
    let ctx_b: CtxFni = Box::new(|ctx_src: i64| {
        let _a = p("fixture.rs:67:34 closure");
        let k: bool = d() || ctx_src < 0;
        let _u: i64 = 40;
        let x: i64 = 'b: {
            if k {
                break 'b 10;
            }
            20
        };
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
        let _a = p("fixture.rs:89:8 CtxObjI::run");
        let k: bool = d() || ctx_src < 0;
        let _u: i64 = 40;
        let x: i64 = 'b: {
            if k {
                break 'b 10;
            }
            20
        };
        sink(x);
    }
}

pub fn flow_value_cond_any_method() {
    let _a = p("fixture.rs:103:8 flow_value_cond_any_method");
    let ctx_s = source();
    let ctx_a: Box<dyn std::any::Any> = Box::new(CtxObjI);
    let ctx_d = ctx_a.downcast::<CtxObjI>();
    let ctx_o = ctx_d.unwrap();
    ctx_o.run(ctx_s);
}

type CtxFnc = Box<dyn Fn(i64)>;

pub fn ctrl_1_any_downcast() {
    let _a = p("fixture.rs:114:8 ctrl_1_any_downcast");
    let ctx_s = source();
    let ctx_b: CtxFnc = Box::new(|ctx_src: i64| {
        let _a = p("fixture.rs:117:34 closure");
        let k: bool = d() || 30 < 0;
        let _u: i64 = ctx_src;
        let x: i64 = 'b: {
            if k {
                break 'b 10;
            }
            20
        };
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
        let _a = p("fixture.rs:139:8 CtxObjC::run");
        let k: bool = d() || 30 < 0;
        let _u: i64 = ctx_src;
        let x: i64 = 'b: {
            if k {
                break 'b 10;
            }
            20
        };
        sink(x);
    }
}

pub fn ctrl_1_any_method() {
    let _a = p("fixture.rs:153:8 ctrl_1_any_method");
    let ctx_s = source();
    let ctx_a: Box<dyn std::any::Any> = Box::new(CtxObjC);
    let ctx_d = ctx_a.downcast::<CtxObjC>();
    let ctx_o = ctx_d.unwrap();
    ctx_o.run(ctx_s);
}

type CtxFnse = Box<dyn Fn(String)>;

pub fn flow_value_break_string_any_downcast() {
    let _a = p("fixture.rs:164:8 flow_value_break_string_any_downcast");
    let ctx_s = source_string();
    let ctx_b: CtxFnse = Box::new(|ctx_src: String| {
        let _a = p("fixture.rs:167:35 closure");
        let k: bool = d() || 30 < 0;
        let _u: String = "c40".to_string();
        let x: String = 'b: {
            if k {
                break 'b ctx_src;
            }
            "c20".to_string()
        };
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
        let _a = p("fixture.rs:189:8 CtxObjSE::run");
        let k: bool = d() || 30 < 0;
        let _u: String = "c40".to_string();
        let x: String = 'b: {
            if k {
                break 'b ctx_src;
            }
            "c20".to_string()
        };
        sink_string(x);
    }
}

pub fn flow_value_break_string_any_method() {
    let _a = p("fixture.rs:203:8 flow_value_break_string_any_method");
    let ctx_s = source_string();
    let ctx_a: Box<dyn std::any::Any> = Box::new(CtxObjSE);
    let ctx_d = ctx_a.downcast::<CtxObjSE>();
    let ctx_o = ctx_d.unwrap();
    ctx_o.run(ctx_s);
}

type CtxFnsc = Box<dyn Fn(String)>;

pub fn ctrl_2_any_downcast() {
    let _a = p("fixture.rs:214:8 ctrl_2_any_downcast");
    let ctx_s = source_string();
    let ctx_b: CtxFnsc = Box::new(|ctx_src: String| {
        let _a = p("fixture.rs:217:35 closure");
        let k: bool = d() || 30 < 0;
        let _u: String = ctx_src;
        let x: String = 'b: {
            if k {
                break 'b "c10".to_string();
            }
            "c20".to_string()
        };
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
        let _a = p("fixture.rs:239:8 CtxObjSC::run");
        let k: bool = d() || 30 < 0;
        let _u: String = ctx_src;
        let x: String = 'b: {
            if k {
                break 'b "c10".to_string();
            }
            "c20".to_string()
        };
        sink_string(x);
    }
}

pub fn ctrl_2_any_method() {
    let _a = p("fixture.rs:253:8 ctrl_2_any_method");
    let ctx_s = source_string();
    let ctx_a: Box<dyn std::any::Any> = Box::new(CtxObjSC);
    let ctx_d = ctx_a.downcast::<CtxObjSC>();
    let ctx_o = ctx_d.unwrap();
    ctx_o.run(ctx_s);
}
