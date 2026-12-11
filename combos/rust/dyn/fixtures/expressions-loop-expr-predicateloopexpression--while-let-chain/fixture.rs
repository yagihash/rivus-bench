use crate::rt::{p, t};

pub fn fixture() {
    let _a = p("fixture.rs:3:8 fixture");
    t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{d, sink, sink_string, source, source_string};

type CtxFne = Box<dyn Fn(i64)>;

pub fn flow_chain_first_any_downcast() {
    let _a = p("fixture.rs:14:8 flow_chain_first_any_downcast");
    let ctx_s = source();
    let ctx_b: CtxFne = Box::new(|ctx_src: i64| {
        let _a = p("fixture.rs:17:34 closure");
        let a1: i64 = ctx_src;
        let b1: i64 = 20;
        let mut o1: Option<i64> = if d() {
            Some(a1)
        } else {
            None
        };
        let o2: Option<i64> = if d() {
            Some(b1)
        } else {
            None
        };
        let mut x: i64 = 30;
        let _u: i64 = 40;
        while let Some(a) = o1 && let Some(b) = &o2 {
            x = a + b;
            o1 = None;
        }
        sink(x);
    });
    let ctx_a: Box<dyn std::any::Any> = Box::new(ctx_b);
    let ctx_d = ctx_a.downcast_ref::<CtxFne>();
    let ctx_f: &Box<dyn Fn(i64)> =
        ctx_d.unwrap();
    ctx_f(ctx_s);
}

type CtxFnc = Box<dyn Fn(i64)>;

pub fn ctrl_1_any_downcast() {
    let _a = p("fixture.rs:48:8 ctrl_1_any_downcast");
    let ctx_s = source();
    let ctx_b: CtxFnc = Box::new(|ctx_src: i64| {
        let _a = p("fixture.rs:51:34 closure");
        let a1: i64 = 10;
        let b1: i64 = 20;
        let mut o1: Option<i64> = if d() {
            Some(a1)
        } else {
            None
        };
        let o2: Option<i64> = if d() {
            Some(b1)
        } else {
            None
        };
        let mut x: i64 = 30;
        let _u: i64 = ctx_src;
        while let Some(a) = o1 && let Some(b) = &o2 {
            x = a + b;
            o1 = None;
        }
        sink(x);
    });
    let ctx_a: Box<dyn std::any::Any> = Box::new(ctx_b);
    let ctx_d = ctx_a.downcast_ref::<CtxFnc>();
    let ctx_f: &Box<dyn Fn(i64)> =
        ctx_d.unwrap();
    ctx_f(ctx_s);
}

type CtxFnse = Box<dyn Fn(String)>;

pub fn flow_chain_first_string_any_downcast() {
    let _a = p("fixture.rs:82:8 flow_chain_first_string_any_downcast");
    let ctx_s = source_string();
    let ctx_b: CtxFnse = Box::new(|ctx_src: String| {
        let _a = p("fixture.rs:85:35 closure");
        let a1: String = ctx_src;
        let b1: String = "c20".to_string();
        let mut o1: Option<String> = if d() {
            Some(a1)
        } else {
            None
        };
        let o2: Option<String> = if d() {
            Some(b1)
        } else {
            None
        };
        let mut x: String = "c30".to_string();
        let _u: String = "c40".to_string();
        while let Some(a) = o1 && let Some(b) = &o2 {
            x = a + b;
            o1 = None;
        }
        sink_string(x);
    });
    let ctx_a: Box<dyn std::any::Any> = Box::new(ctx_b);
    let ctx_d = ctx_a.downcast_ref::<CtxFnse>();
    let ctx_f: &Box<dyn Fn(String)> =
        ctx_d.unwrap();
    ctx_f(ctx_s);
}

type CtxFnsc = Box<dyn Fn(String)>;

pub fn ctrl_2_any_downcast() {
    let _a = p("fixture.rs:116:8 ctrl_2_any_downcast");
    let ctx_s = source_string();
    let ctx_b: CtxFnsc = Box::new(|ctx_src: String| {
        let _a = p("fixture.rs:119:35 closure");
        let a1: String = "c10".to_string();
        let b1: String = "c20".to_string();
        let mut o1: Option<String> = if d() {
            Some(a1)
        } else {
            None
        };
        let o2: Option<String> = if d() {
            Some(b1)
        } else {
            None
        };
        let mut x: String = "c30".to_string();
        let _u: String = ctx_src;
        while let Some(a) = o1 && let Some(b) = &o2 {
            x = a + b;
            o1 = None;
        }
        sink_string(x);
    });
    let ctx_a: Box<dyn std::any::Any> = Box::new(ctx_b);
    let ctx_d = ctx_a.downcast_ref::<CtxFnsc>();
    let ctx_f: &Box<dyn Fn(String)> =
        ctx_d.unwrap();
    ctx_f(ctx_s);
}
