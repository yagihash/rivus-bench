use crate::rt::{p, t};

pub fn fixture() {
    let _a = p("fixture.rs:3:8 fixture");
    t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{d, sink, sink_string, source, source_string};

type CtxFne = Box<dyn Fn(i64)>;

pub fn flow_first_any_downcast() {
    let _a = p("fixture.rs:14:8 flow_first_any_downcast");
    let ctx_s = source();
    let ctx_b: CtxFne = Box::new(|ctx_src: i64| {
        let _a = p("fixture.rs:17:34 closure");
        let _k = 40;
        let x = ctx_src;
        let y = 20;
        let a = [x, y];
        let i = ((30 / 10) & 1) as usize;
        let f = a[0].clone();
        let t = a[i].clone();
        let r = if crate::rt::d() { f } else { t };
        sink(r);
    });
    let ctx_a: Box<dyn std::any::Any> = Box::new(ctx_b);
    let ctx_d = ctx_a.downcast_ref::<CtxFne>();
    let ctx_f: &Box<dyn Fn(i64)> =
        ctx_d.unwrap();
    ctx_f(ctx_s);
}

type CtxFni = Box<dyn Fn(i64)>;

pub fn flow_select_any_downcast() {
    let _a = p("fixture.rs:38:8 flow_select_any_downcast");
    let ctx_s = source();
    let ctx_b: CtxFni = Box::new(|ctx_src: i64| {
        let _a = p("fixture.rs:41:34 closure");
        let _k = 40;
        let x = 10;
        let y = 20;
        let a = [x, y];
        let i = ((ctx_src / 10) & 1) as usize;
        let f = a[0].clone();
        let t = a[i].clone();
        let r = if crate::rt::d() { f } else { t };
        sink(r);
    });
    let ctx_a: Box<dyn std::any::Any> = Box::new(ctx_b);
    let ctx_d = ctx_a.downcast_ref::<CtxFni>();
    let ctx_f: &Box<dyn Fn(i64)> =
        ctx_d.unwrap();
    ctx_f(ctx_s);
}

type CtxFnc = Box<dyn Fn(i64)>;

pub fn ctrl_1_any_downcast() {
    let _a = p("fixture.rs:62:8 ctrl_1_any_downcast");
    let ctx_s = source();
    let ctx_b: CtxFnc = Box::new(|ctx_src: i64| {
        let _a = p("fixture.rs:65:34 closure");
        let _k = ctx_src;
        let x = 10;
        let y = 20;
        let a = [x, y];
        let i = ((30 / 10) & 1) as usize;
        let f = a[0].clone();
        let t = a[i].clone();
        let r = if crate::rt::d() { f } else { t };
        sink(r);
    });
    let ctx_a: Box<dyn std::any::Any> = Box::new(ctx_b);
    let ctx_d = ctx_a.downcast_ref::<CtxFnc>();
    let ctx_f: &Box<dyn Fn(i64)> =
        ctx_d.unwrap();
    ctx_f(ctx_s);
}

type CtxFnse = Box<dyn Fn(String)>;

pub fn flow_first_string_any_downcast() {
    let _a = p("fixture.rs:86:8 flow_first_string_any_downcast");
    let ctx_s = source_string();
    let ctx_b: CtxFnse = Box::new(|ctx_src: String| {
        let _a = p("fixture.rs:89:35 closure");
        let _k = "c40".to_string();
        let x = ctx_src;
        let y = "c20".to_string();
        let a = [x, y];
        let i = ((30 / 10) & 1) as usize;
        let f = a[0].clone();
        let t = a[i].clone();
        let r = if crate::rt::d() { f } else { t };
        sink_string(r);
    });
    let ctx_a: Box<dyn std::any::Any> = Box::new(ctx_b);
    let ctx_d = ctx_a.downcast_ref::<CtxFnse>();
    let ctx_f: &Box<dyn Fn(String)> =
        ctx_d.unwrap();
    ctx_f(ctx_s);
}

type CtxFnsc = Box<dyn Fn(String)>;

pub fn ctrl_2_any_downcast() {
    let _a = p("fixture.rs:110:8 ctrl_2_any_downcast");
    let ctx_s = source_string();
    let ctx_b: CtxFnsc = Box::new(|ctx_src: String| {
        let _a = p("fixture.rs:113:35 closure");
        let _k = ctx_src;
        let x = "c10".to_string();
        let y = "c20".to_string();
        let a = [x, y];
        let i = ((30 / 10) & 1) as usize;
        let f = a[0].clone();
        let t = a[i].clone();
        let r = if crate::rt::d() { f } else { t };
        sink_string(r);
    });
    let ctx_a: Box<dyn std::any::Any> = Box::new(ctx_b);
    let ctx_d = ctx_a.downcast_ref::<CtxFnsc>();
    let ctx_f: &Box<dyn Fn(String)> =
        ctx_d.unwrap();
    ctx_f(ctx_s);
}
