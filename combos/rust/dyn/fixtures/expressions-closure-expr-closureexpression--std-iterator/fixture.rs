use crate::rt::{p, t};

pub fn fixture() {
    let _a = p("fixture.rs:3:8 fixture");
    t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{d, sink, sink_string, source, source_string};

type CtxFne = Box<dyn Fn(i64)>;

pub fn flow_item_first_any_downcast() {
    let _a = p("fixture.rs:14:8 flow_item_first_any_downcast");
    let ctx_s = source();
    let ctx_b: CtxFne = Box::new(|ctx_src: i64| {
        let _a = p("fixture.rs:17:34 closure");
        let i1: i64 = ctx_src;
        let i2: i64 = 30;
        let items: [i64; 2] = [i1, i2];
        let u: i64 = 40;
        let it = items.iter();
        let kept = it.filter(|x| {
            let _a = p("fixture.rs:24:30 closure");
            10 < 25 && **x == **x
        });
        let mapped = kept.map(|x| {
            let _a = p("fixture.rs:28:31 closure");
            x.clone()
        });
        let z: i64 = 0;
        let total = mapped.fold(z, |acc, x| {
            let _a = p("fixture.rs:33:36 closure");
            if crate::rt::d() { acc } else { x }
        });
        sink(total);
    });
    let ctx_a: Box<dyn std::any::Any> = Box::new(ctx_b);
    let ctx_d = ctx_a.downcast_ref::<CtxFne>();
    let ctx_f: &Box<dyn Fn(i64)> =
        ctx_d.unwrap();
    ctx_f(ctx_s);
}

type CtxFni = Box<dyn Fn(i64)>;

pub fn flow_filter_threshold_any_downcast() {
    let _a = p("fixture.rs:48:8 flow_filter_threshold_any_downcast");
    let ctx_s = source();
    let ctx_b: CtxFni = Box::new(|ctx_src: i64| {
        let _a = p("fixture.rs:51:34 closure");
        let i1: i64 = 20;
        let i2: i64 = 30;
        let items: [i64; 2] = [i1, i2];
        let u: i64 = 40;
        let it = items.iter();
        let kept = it.filter(|x| {
            let _a = p("fixture.rs:58:30 closure");
            ctx_src < 25 && **x == **x
        });
        let mapped = kept.map(|x| {
            let _a = p("fixture.rs:62:31 closure");
            x.clone()
        });
        let z: i64 = 0;
        let total = mapped.fold(z, |acc, x| {
            let _a = p("fixture.rs:67:36 closure");
            if crate::rt::d() { acc } else { x }
        });
        sink(total);
    });
    let ctx_a: Box<dyn std::any::Any> = Box::new(ctx_b);
    let ctx_d = ctx_a.downcast_ref::<CtxFni>();
    let ctx_f: &Box<dyn Fn(i64)> =
        ctx_d.unwrap();
    ctx_f(ctx_s);
}

type CtxFnc = Box<dyn Fn(i64)>;

pub fn ctrl_1_any_downcast() {
    let _a = p("fixture.rs:82:8 ctrl_1_any_downcast");
    let ctx_s = source();
    let ctx_b: CtxFnc = Box::new(|ctx_src: i64| {
        let _a = p("fixture.rs:85:34 closure");
        let i1: i64 = 20;
        let i2: i64 = 30;
        let items: [i64; 2] = [i1, i2];
        let u: i64 = ctx_src;
        let it = items.iter();
        let kept = it.filter(|x| {
            let _a = p("fixture.rs:92:30 closure");
            10 < 25 && **x == **x
        });
        let mapped = kept.map(|x| {
            let _a = p("fixture.rs:96:31 closure");
            x.clone()
        });
        let z: i64 = 0;
        let total = mapped.fold(z, |acc, x| {
            let _a = p("fixture.rs:101:36 closure");
            if crate::rt::d() { acc } else { x }
        });
        sink(total);
    });
    let ctx_a: Box<dyn std::any::Any> = Box::new(ctx_b);
    let ctx_d = ctx_a.downcast_ref::<CtxFnc>();
    let ctx_f: &Box<dyn Fn(i64)> =
        ctx_d.unwrap();
    ctx_f(ctx_s);
}

type CtxFnse = Box<dyn Fn(String)>;

pub fn flow_item_first_string_any_downcast() {
    let _a = p("fixture.rs:116:8 flow_item_first_string_any_downcast");
    let ctx_s = source_string();
    let ctx_b: CtxFnse = Box::new(|ctx_src: String| {
        let _a = p("fixture.rs:119:35 closure");
        let i1: String = ctx_src;
        let i2: String = "c30".to_string();
        let items: [String; 2] = [i1, i2];
        let u: String = "c40".to_string();
        let it = items.iter();
        let kept = it.filter(|x| {
            let _a = p("fixture.rs:126:30 closure");
            10 < 25 && **x == **x
        });
        let mapped = kept.map(|x| {
            let _a = p("fixture.rs:130:31 closure");
            x.clone()
        });
        let z: String = String::new();
        let total = mapped.fold(z, |acc, x| {
            let _a = p("fixture.rs:135:36 closure");
            if crate::rt::d() { acc } else { x }
        });
        sink_string(total);
    });
    let ctx_a: Box<dyn std::any::Any> = Box::new(ctx_b);
    let ctx_d = ctx_a.downcast_ref::<CtxFnse>();
    let ctx_f: &Box<dyn Fn(String)> =
        ctx_d.unwrap();
    ctx_f(ctx_s);
}

type CtxFnsc = Box<dyn Fn(String)>;

pub fn ctrl_2_any_downcast() {
    let _a = p("fixture.rs:150:8 ctrl_2_any_downcast");
    let ctx_s = source_string();
    let ctx_b: CtxFnsc = Box::new(|ctx_src: String| {
        let _a = p("fixture.rs:153:35 closure");
        let i1: String = "c20".to_string();
        let i2: String = "c30".to_string();
        let items: [String; 2] = [i1, i2];
        let u: String = ctx_src;
        let it = items.iter();
        let kept = it.filter(|x| {
            let _a = p("fixture.rs:160:30 closure");
            10 < 25 && **x == **x
        });
        let mapped = kept.map(|x| {
            let _a = p("fixture.rs:164:31 closure");
            x.clone()
        });
        let z: String = String::new();
        let total = mapped.fold(z, |acc, x| {
            let _a = p("fixture.rs:169:36 closure");
            if crate::rt::d() { acc } else { x }
        });
        sink_string(total);
    });
    let ctx_a: Box<dyn std::any::Any> = Box::new(ctx_b);
    let ctx_d = ctx_a.downcast_ref::<CtxFnsc>();
    let ctx_f: &Box<dyn Fn(String)> =
        ctx_d.unwrap();
    ctx_f(ctx_s);
}
