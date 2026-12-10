use crate::rt::{p, t};

pub fn fixture() {
    let _a = p("fixture.rs:3:8 fixture");
    t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{sink, sink_string, source, source_string};

type CtxFne = Box<dyn Fn(i64)>;

pub fn flow_scope_join_any_downcast() {
    let _a = p("fixture.rs:14:8 flow_scope_join_any_downcast");
    let ctx_s = source();
    let ctx_b: CtxFne = Box::new(|ctx_src: i64| {
        let _a = p("fixture.rs:17:34 closure");
        let x: i64 = ctx_src;
        let y: i64 = 20;
        let mut out: i64 = 0;
        std::thread::scope(|s| {
            let _a = p("fixture.rs:22:29 closure");
            let h = s.spawn(move || {
                let _a = p("fixture.rs:24:29 inner");
                x.clone()
            });
            let r = h.join();
            out = r.unwrap();
        });
        sink(out);
    });
    let ctx_a: Box<dyn std::any::Any> = Box::new(ctx_b);
    let ctx_d = ctx_a.downcast_ref::<CtxFne>();
    let ctx_f: &Box<dyn Fn(i64)> =
        ctx_d.unwrap();
    ctx_f(ctx_s);
}

type CtxFnc = Box<dyn Fn(i64)>;

pub fn ctrl_1_any_downcast() {
    let _a = p("fixture.rs:42:8 ctrl_1_any_downcast");
    let ctx_s = source();
    let ctx_b: CtxFnc = Box::new(|ctx_src: i64| {
        let _a = p("fixture.rs:45:34 closure");
        let x: i64 = 10;
        let y: i64 = ctx_src;
        let mut out: i64 = 0;
        std::thread::scope(|s| {
            let _a = p("fixture.rs:50:29 closure");
            let h = s.spawn(move || {
                let _a = p("fixture.rs:52:29 inner");
                x.clone()
            });
            let r = h.join();
            out = r.unwrap();
        });
        sink(out);
    });
    let ctx_a: Box<dyn std::any::Any> = Box::new(ctx_b);
    let ctx_d = ctx_a.downcast_ref::<CtxFnc>();
    let ctx_f: &Box<dyn Fn(i64)> =
        ctx_d.unwrap();
    ctx_f(ctx_s);
}

type CtxFnse = Box<dyn Fn(String)>;

pub fn flow_scope_join_string_any_downcast() {
    let _a = p("fixture.rs:70:8 flow_scope_join_string_any_downcast");
    let ctx_s = source_string();
    let ctx_b: CtxFnse = Box::new(|ctx_src: String| {
        let _a = p("fixture.rs:73:35 closure");
        let x: String = ctx_src;
        let y: String = "c20".to_string();
        let mut out: String = String::new();
        std::thread::scope(|s| {
            let _a = p("fixture.rs:78:29 closure");
            let h = s.spawn(move || {
                let _a = p("fixture.rs:80:29 inner");
                x.clone()
            });
            let r = h.join();
            out = r.unwrap();
        });
        sink_string(out);
    });
    let ctx_a: Box<dyn std::any::Any> = Box::new(ctx_b);
    let ctx_d = ctx_a.downcast_ref::<CtxFnse>();
    let ctx_f: &Box<dyn Fn(String)> =
        ctx_d.unwrap();
    ctx_f(ctx_s);
}

type CtxFnsc = Box<dyn Fn(String)>;

pub fn ctrl_2_any_downcast() {
    let _a = p("fixture.rs:98:8 ctrl_2_any_downcast");
    let ctx_s = source_string();
    let ctx_b: CtxFnsc = Box::new(|ctx_src: String| {
        let _a = p("fixture.rs:101:35 closure");
        let x: String = "c10".to_string();
        let y: String = ctx_src;
        let mut out: String = String::new();
        std::thread::scope(|s| {
            let _a = p("fixture.rs:106:29 closure");
            let h = s.spawn(move || {
                let _a = p("fixture.rs:108:29 inner");
                x.clone()
            });
            let r = h.join();
            out = r.unwrap();
        });
        sink_string(out);
    });
    let ctx_a: Box<dyn std::any::Any> = Box::new(ctx_b);
    let ctx_d = ctx_a.downcast_ref::<CtxFnsc>();
    let ctx_f: &Box<dyn Fn(String)> =
        ctx_d.unwrap();
    ctx_f(ctx_s);
}
