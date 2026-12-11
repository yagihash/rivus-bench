use crate::rt::{p, t};

pub fn fixture() {
    let _a = p("fixture.rs:3:8 fixture");
    t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{d, sink, source};

type CtxFne = Box<dyn Fn(i64) -> i64>;

pub fn flow_value_break_any_downcast() {
    let _a = p("fixture.rs:14:8 flow_value_break_any_downcast");
    let ctx_s = source();
    let ctx_b: CtxFne = Box::new(|ctx_src: i64| -> i64 {
        let _a = p("fixture.rs:17:34 closure");
        let k: bool = d() || 30 < 0;
        let _u: i64 = 40;
        let x: i64 = 'b: {
            if k {
                break 'b ctx_src;
            }
            20
        };
        x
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
        let k: bool = d() || 30 < 0;
        let _u: i64 = 40;
        let x: i64 = 'b: {
            if k {
                break 'b ctx_src;
            }
            20
        };
        x
    }
}

pub fn flow_value_break_any_method() {
    let _a = p("fixture.rs:54:8 flow_value_break_any_method");
    let ctx_s = source();
    let ctx_a: Box<dyn std::any::Any> = Box::new(CtxObjE);
    let ctx_d = ctx_a.downcast::<CtxObjE>();
    let ctx_o = ctx_d.unwrap();
    let ctx_r = ctx_o.run(ctx_s);
    sink(ctx_r);
}

type CtxFni = Box<dyn Fn(i64) -> i64>;

pub fn flow_value_cond_any_downcast() {
    let _a = p("fixture.rs:66:8 flow_value_cond_any_downcast");
    let ctx_s = source();
    let ctx_b: CtxFni = Box::new(|ctx_src: i64| -> i64 {
        let _a = p("fixture.rs:69:34 closure");
        let k: bool = d() || ctx_src < 0;
        let _u: i64 = 40;
        let x: i64 = 'b: {
            if k {
                break 'b 10;
            }
            20
        };
        x
    });
    let ctx_a: Box<dyn std::any::Any> = Box::new(ctx_b);
    let ctx_d = ctx_a.downcast_ref::<CtxFni>();
    let ctx_f: &Box<dyn Fn(i64) -> i64> =
        ctx_d.unwrap();
    let ctx_r = ctx_f(ctx_s);
    sink(ctx_r);
}

struct CtxObjI;

impl CtxObjI {
    fn run(&self, ctx_src: i64) -> i64 {
        let _a = p("fixture.rs:92:8 CtxObjI::run");
        let k: bool = d() || ctx_src < 0;
        let _u: i64 = 40;
        let x: i64 = 'b: {
            if k {
                break 'b 10;
            }
            20
        };
        x
    }
}

pub fn flow_value_cond_any_method() {
    let _a = p("fixture.rs:106:8 flow_value_cond_any_method");
    let ctx_s = source();
    let ctx_a: Box<dyn std::any::Any> = Box::new(CtxObjI);
    let ctx_d = ctx_a.downcast::<CtxObjI>();
    let ctx_o = ctx_d.unwrap();
    let ctx_r = ctx_o.run(ctx_s);
    sink(ctx_r);
}

type CtxFnc = Box<dyn Fn(i64) -> i64>;

pub fn ctrl_1_any_downcast() {
    let _a = p("fixture.rs:118:8 ctrl_1_any_downcast");
    let ctx_s = source();
    let ctx_b: CtxFnc = Box::new(|ctx_src: i64| -> i64 {
        let _a = p("fixture.rs:121:34 closure");
        let k: bool = d() || 30 < 0;
        let _u: i64 = ctx_src;
        let x: i64 = 'b: {
            if k {
                break 'b 10;
            }
            20
        };
        x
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
        let _a = p("fixture.rs:144:8 CtxObjC::run");
        let k: bool = d() || 30 < 0;
        let _u: i64 = ctx_src;
        let x: i64 = 'b: {
            if k {
                break 'b 10;
            }
            20
        };
        x
    }
}

pub fn ctrl_1_any_method() {
    let _a = p("fixture.rs:158:8 ctrl_1_any_method");
    let ctx_s = source();
    let ctx_a: Box<dyn std::any::Any> = Box::new(CtxObjC);
    let ctx_d = ctx_a.downcast::<CtxObjC>();
    let ctx_o = ctx_d.unwrap();
    let ctx_r = ctx_o.run(ctx_s);
    sink(ctx_r);
}
