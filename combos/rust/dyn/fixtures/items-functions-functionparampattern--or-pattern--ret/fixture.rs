use crate::rt::{p, t};

pub fn fixture() {
    let _a = p("fixture.rs:3:8 fixture");
    t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{d, sink, source};

fn flow_ok_arm_any_downcast_open(
    (Ok(x)
    | Err(x)): Result<i64, i64>,
) -> i64 {
    let _a = p("fixture.rs:12:4 flow_ok_arm_any_downcast_open");
    x
}

type CtxFne = Box<dyn Fn(i64) -> i64>;

pub fn flow_ok_arm_any_downcast() {
    let _a = p("fixture.rs:22:8 flow_ok_arm_any_downcast");
    let ctx_s = source();
    let ctx_b: CtxFne = Box::new(|ctx_src: i64| -> i64 {
        let _a = p("fixture.rs:25:34 closure");
        let a: i64 = ctx_src;
        let b: i64 = 20;
        let u: i64 = 30;
        let v: Result<i64, i64>;
        if d() {
            v = Ok(a);
        } else {
            v = Err(b);
        }
        let r = flow_ok_arm_any_downcast_open(v);
        r
    });
    let ctx_a: Box<dyn std::any::Any> = Box::new(ctx_b);
    let ctx_d = ctx_a.downcast_ref::<CtxFne>();
    let ctx_f: &Box<dyn Fn(i64) -> i64> =
        ctx_d.unwrap();
    let ctx_r = ctx_f(ctx_s);
    sink(ctx_r);
}

fn flow_ok_arm_any_method_open(
    (Ok(x)
    | Err(x)): Result<i64, i64>,
) -> i64 {
    let _a = p("fixture.rs:47:4 flow_ok_arm_any_method_open");
    x
}

struct CtxObjE;

impl CtxObjE {
    fn run(&self, ctx_src: i64) -> i64 {
        let _a = p("fixture.rs:58:8 CtxObjE::run");
        let a: i64 = ctx_src;
        let b: i64 = 20;
        let u: i64 = 30;
        let v: Result<i64, i64>;
        if d() {
            v = Ok(a);
        } else {
            v = Err(b);
        }
        let r = flow_ok_arm_any_method_open(v);
        r
    }
}

pub fn flow_ok_arm_any_method() {
    let _a = p("fixture.rs:74:8 flow_ok_arm_any_method");
    let ctx_s = source();
    let ctx_a: Box<dyn std::any::Any> = Box::new(CtxObjE);
    let ctx_d = ctx_a.downcast::<CtxObjE>();
    let ctx_o = ctx_d.unwrap();
    let ctx_r = ctx_o.run(ctx_s);
    sink(ctx_r);
}

fn ctrl_1_any_downcast_open(
    (Ok(x)
    | Err(x)): Result<i64, i64>,
) -> i64 {
    let _a = p("fixture.rs:84:4 ctrl_1_any_downcast_open");
    x
}

type CtxFnc = Box<dyn Fn(i64) -> i64>;

pub fn ctrl_1_any_downcast() {
    let _a = p("fixture.rs:94:8 ctrl_1_any_downcast");
    let ctx_s = source();
    let ctx_b: CtxFnc = Box::new(|ctx_src: i64| -> i64 {
        let _a = p("fixture.rs:97:34 closure");
        let a: i64 = 10;
        let b: i64 = 20;
        let u: i64 = ctx_src;
        let v: Result<i64, i64>;
        if d() {
            v = Ok(a);
        } else {
            v = Err(b);
        }
        let r = ctrl_1_any_downcast_open(v);
        r
    });
    let ctx_a: Box<dyn std::any::Any> = Box::new(ctx_b);
    let ctx_d = ctx_a.downcast_ref::<CtxFnc>();
    let ctx_f: &Box<dyn Fn(i64) -> i64> =
        ctx_d.unwrap();
    let ctx_r = ctx_f(ctx_s);
    sink(ctx_r);
}

fn ctrl_1_any_method_open(
    (Ok(x)
    | Err(x)): Result<i64, i64>,
) -> i64 {
    let _a = p("fixture.rs:119:4 ctrl_1_any_method_open");
    x
}

struct CtxObjC;

impl CtxObjC {
    fn run(&self, ctx_src: i64) -> i64 {
        let _a = p("fixture.rs:130:8 CtxObjC::run");
        let a: i64 = 10;
        let b: i64 = 20;
        let u: i64 = ctx_src;
        let v: Result<i64, i64>;
        if d() {
            v = Ok(a);
        } else {
            v = Err(b);
        }
        let r = ctrl_1_any_method_open(v);
        r
    }
}

pub fn ctrl_1_any_method() {
    let _a = p("fixture.rs:146:8 ctrl_1_any_method");
    let ctx_s = source();
    let ctx_a: Box<dyn std::any::Any> = Box::new(CtxObjC);
    let ctx_d = ctx_a.downcast::<CtxObjC>();
    let ctx_o = ctx_d.unwrap();
    let ctx_r = ctx_o.run(ctx_s);
    sink(ctx_r);
}
