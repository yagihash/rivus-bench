use crate::rt::{p, t};

pub fn fixture() {
    let _a = p("fixture.rs:3:8 fixture");
    t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{d, sink, sink_string, source, source_string};

type CtxFne = Box<dyn Fn(i64)>;

pub fn flow_value_first_any_downcast() {
    let _a = p("fixture.rs:14:8 flow_value_first_any_downcast");
    let ctx_s = source();
    let ctx_b: CtxFne = Box::new(|ctx_src: i64| {
        let _a = p("fixture.rs:17:34 closure");
        let k: i64 = if d() || 30 < 0 {
            1
        } else {
            2
        };
        let _u: i64 = 40;
        let mut i: i64 = 0;
        let x: i64 = loop {
            i += 1;
            if i == 1 && k == 1 {
                break ctx_src;
            }
            if i == 2 {
                break 20;
            }
        };
        sink(x);
    });
    let ctx_a: Box<dyn std::any::Any> = Box::new(ctx_b);
    let ctx_d = ctx_a.downcast_ref::<CtxFne>();
    let ctx_f: &Box<dyn Fn(i64)> =
        ctx_d.unwrap();
    ctx_f(ctx_s);
}

type CtxFni = Box<dyn Fn(i64)>;

pub fn flow_value_exit_any_downcast() {
    let _a = p("fixture.rs:46:8 flow_value_exit_any_downcast");
    let ctx_s = source();
    let ctx_b: CtxFni = Box::new(|ctx_src: i64| {
        let _a = p("fixture.rs:49:34 closure");
        let k: i64 = if d() || ctx_src < 0 {
            1
        } else {
            2
        };
        let _u: i64 = 40;
        let mut i: i64 = 0;
        let x: i64 = loop {
            i += 1;
            if i == 1 && k == 1 {
                break 10;
            }
            if i == 2 {
                break 20;
            }
        };
        sink(x);
    });
    let ctx_a: Box<dyn std::any::Any> = Box::new(ctx_b);
    let ctx_d = ctx_a.downcast_ref::<CtxFni>();
    let ctx_f: &Box<dyn Fn(i64)> =
        ctx_d.unwrap();
    ctx_f(ctx_s);
}

type CtxFnc = Box<dyn Fn(i64)>;

pub fn ctrl_1_any_downcast() {
    let _a = p("fixture.rs:78:8 ctrl_1_any_downcast");
    let ctx_s = source();
    let ctx_b: CtxFnc = Box::new(|ctx_src: i64| {
        let _a = p("fixture.rs:81:34 closure");
        let k: i64 = if d() || 30 < 0 {
            1
        } else {
            2
        };
        let _u: i64 = ctx_src;
        let mut i: i64 = 0;
        let x: i64 = loop {
            i += 1;
            if i == 1 && k == 1 {
                break 10;
            }
            if i == 2 {
                break 20;
            }
        };
        sink(x);
    });
    let ctx_a: Box<dyn std::any::Any> = Box::new(ctx_b);
    let ctx_d = ctx_a.downcast_ref::<CtxFnc>();
    let ctx_f: &Box<dyn Fn(i64)> =
        ctx_d.unwrap();
    ctx_f(ctx_s);
}

type CtxFnse = Box<dyn Fn(String)>;

pub fn flow_value_first_string_any_downcast() {
    let _a = p("fixture.rs:110:8 flow_value_first_string_any_downcast");
    let ctx_s = source_string();
    let ctx_b: CtxFnse = Box::new(|ctx_src: String| {
        let _a = p("fixture.rs:113:35 closure");
        let k: i64 = if d() || 30 < 0 {
            1
        } else {
            2
        };
        let _u: String = "c40".to_string();
        let mut i: i64 = 0;
        let x: String = loop {
            i += 1;
            if i == 1 && k == 1 {
                break ctx_src;
            }
            if i == 2 {
                break "c20".to_string();
            }
        };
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
    let _a = p("fixture.rs:142:8 ctrl_2_any_downcast");
    let ctx_s = source_string();
    let ctx_b: CtxFnsc = Box::new(|ctx_src: String| {
        let _a = p("fixture.rs:145:35 closure");
        let k: i64 = if d() || 30 < 0 {
            1
        } else {
            2
        };
        let _u: String = ctx_src;
        let mut i: i64 = 0;
        let x: String = loop {
            i += 1;
            if i == 1 && k == 1 {
                break "c10".to_string();
            }
            if i == 2 {
                break "c20".to_string();
            }
        };
        sink_string(x);
    });
    let ctx_a: Box<dyn std::any::Any> = Box::new(ctx_b);
    let ctx_d = ctx_a.downcast_ref::<CtxFnsc>();
    let ctx_f: &Box<dyn Fn(String)> =
        ctx_d.unwrap();
    ctx_f(ctx_s);
}
