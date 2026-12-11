use crate::rt::{p, t};

pub fn fixture() {
    let _a = p("fixture.rs:3:8 fixture");
    t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{d, sink, sink_string, source, source_string};

fn flow_ok_arm_any_downcast_open(
    (Ok(x)
    | Err(x)): Result<i64, i64>,
) -> i64 {
    let _a = p("fixture.rs:12:4 flow_ok_arm_any_downcast_open");
    x
}

type CtxFne = Box<dyn Fn(i64)>;

pub fn flow_ok_arm_any_downcast() {
    let _a = p("fixture.rs:22:8 flow_ok_arm_any_downcast");
    let ctx_s = source();
    let ctx_b: CtxFne = Box::new(|ctx_src: i64| {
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
        sink(r);
    });
    let ctx_a: Box<dyn std::any::Any> = Box::new(ctx_b);
    let ctx_d = ctx_a.downcast_ref::<CtxFne>();
    let ctx_f: &Box<dyn Fn(i64)> =
        ctx_d.unwrap();
    ctx_f(ctx_s);
}

fn ctrl_1_any_downcast_open(
    (Ok(x)
    | Err(x)): Result<i64, i64>,
) -> i64 {
    let _a = p("fixture.rs:46:4 ctrl_1_any_downcast_open");
    x
}

type CtxFnc = Box<dyn Fn(i64)>;

pub fn ctrl_1_any_downcast() {
    let _a = p("fixture.rs:56:8 ctrl_1_any_downcast");
    let ctx_s = source();
    let ctx_b: CtxFnc = Box::new(|ctx_src: i64| {
        let _a = p("fixture.rs:59:34 closure");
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
        sink(r);
    });
    let ctx_a: Box<dyn std::any::Any> = Box::new(ctx_b);
    let ctx_d = ctx_a.downcast_ref::<CtxFnc>();
    let ctx_f: &Box<dyn Fn(i64)> =
        ctx_d.unwrap();
    ctx_f(ctx_s);
}

fn flow_ok_arm_string_any_downcast_open(
    (Ok(x)
    | Err(x)): Result<String, String>,
) -> String {
    let _a = p("fixture.rs:80:4 flow_ok_arm_string_any_downcast_open");
    x
}

type CtxFnse = Box<dyn Fn(String)>;

pub fn flow_ok_arm_string_any_downcast() {
    let _a = p("fixture.rs:90:8 flow_ok_arm_string_any_downcast");
    let ctx_s = source_string();
    let ctx_b: CtxFnse = Box::new(|ctx_src: String| {
        let _a = p("fixture.rs:93:35 closure");
        let a: String = ctx_src;
        let b: String = "c20".to_string();
        let u: String = "c30".to_string();
        let v: Result<String, String>;
        if d() {
            v = Ok(a);
        } else {
            v = Err(b);
        }
        let r = flow_ok_arm_string_any_downcast_open(v);
        sink_string(r);
    });
    let ctx_a: Box<dyn std::any::Any> = Box::new(ctx_b);
    let ctx_d = ctx_a.downcast_ref::<CtxFnse>();
    let ctx_f: &Box<dyn Fn(String)> =
        ctx_d.unwrap();
    ctx_f(ctx_s);
}

fn ctrl_2_any_downcast_open(
    (Ok(x)
    | Err(x)): Result<String, String>,
) -> String {
    let _a = p("fixture.rs:114:4 ctrl_2_any_downcast_open");
    x
}

type CtxFnsc = Box<dyn Fn(String)>;

pub fn ctrl_2_any_downcast() {
    let _a = p("fixture.rs:124:8 ctrl_2_any_downcast");
    let ctx_s = source_string();
    let ctx_b: CtxFnsc = Box::new(|ctx_src: String| {
        let _a = p("fixture.rs:127:35 closure");
        let a: String = "c10".to_string();
        let b: String = "c20".to_string();
        let u: String = ctx_src;
        let v: Result<String, String>;
        if d() {
            v = Ok(a);
        } else {
            v = Err(b);
        }
        let r = ctrl_2_any_downcast_open(v);
        sink_string(r);
    });
    let ctx_a: Box<dyn std::any::Any> = Box::new(ctx_b);
    let ctx_d = ctx_a.downcast_ref::<CtxFnsc>();
    let ctx_f: &Box<dyn Fn(String)> =
        ctx_d.unwrap();
    ctx_f(ctx_s);
}
