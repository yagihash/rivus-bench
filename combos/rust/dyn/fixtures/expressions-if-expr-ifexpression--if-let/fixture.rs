use crate::rt::{p, t};

pub fn fixture() {
    let _a = p("fixture.rs:3:8 fixture");
    t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{d, sink, sink_string, source, source_string};

type CtxFne = Box<dyn Fn(i64)>;

pub fn flow_let_payload_any_downcast() {
    let _a = p("fixture.rs:14:8 flow_let_payload_any_downcast");
    let ctx_s = source();
    let ctx_b: CtxFne = Box::new(|ctx_src: i64| {
        let _a = p("fixture.rs:17:34 closure");
        let a: i64 = ctx_src;
        let o: Option<i64> = if d() || 30 < 0 {
            None
        } else {
            Some(a)
        };
        let mut x: i64 = 20;
        let _u: i64 = 40;
        if let Some(v) = o {
            x = v;
        }
        sink(x);
    });
    let ctx_a: Box<dyn std::any::Any> = Box::new(ctx_b);
    let ctx_d = ctx_a.downcast_ref::<CtxFne>();
    let ctx_f: &Box<dyn Fn(i64)> =
        ctx_d.unwrap();
    ctx_f(ctx_s);
}

type CtxFni = Box<dyn Fn(i64)>;

pub fn flow_let_tag_any_downcast() {
    let _a = p("fixture.rs:41:8 flow_let_tag_any_downcast");
    let ctx_s = source();
    let ctx_b: CtxFni = Box::new(|ctx_src: i64| {
        let _a = p("fixture.rs:44:34 closure");
        let a: i64 = 10;
        let o: Option<i64> = if d() || ctx_src < 0 {
            None
        } else {
            Some(a)
        };
        let mut x: i64 = 20;
        let _u: i64 = 40;
        if let Some(v) = o {
            x = v;
        }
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
    let _a = p("fixture.rs:68:8 ctrl_1_any_downcast");
    let ctx_s = source();
    let ctx_b: CtxFnc = Box::new(|ctx_src: i64| {
        let _a = p("fixture.rs:71:34 closure");
        let a: i64 = 10;
        let o: Option<i64> = if d() || 30 < 0 {
            None
        } else {
            Some(a)
        };
        let mut x: i64 = 20;
        let _u: i64 = ctx_src;
        if let Some(v) = o {
            x = v;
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

pub fn flow_let_payload_string_any_downcast() {
    let _a = p("fixture.rs:95:8 flow_let_payload_string_any_downcast");
    let ctx_s = source_string();
    let ctx_b: CtxFnse = Box::new(|ctx_src: String| {
        let _a = p("fixture.rs:98:35 closure");
        let a: String = ctx_src;
        let o: Option<String> = if d() || 30 < 0 {
            None
        } else {
            Some(a)
        };
        let mut x: String = "c20".to_string();
        let _u: String = "c40".to_string();
        if let Some(v) = o {
            x = v;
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
    let _a = p("fixture.rs:122:8 ctrl_2_any_downcast");
    let ctx_s = source_string();
    let ctx_b: CtxFnsc = Box::new(|ctx_src: String| {
        let _a = p("fixture.rs:125:35 closure");
        let a: String = "c10".to_string();
        let o: Option<String> = if d() || 30 < 0 {
            None
        } else {
            Some(a)
        };
        let mut x: String = "c20".to_string();
        let _u: String = ctx_src;
        if let Some(v) = o {
            x = v;
        }
        sink_string(x);
    });
    let ctx_a: Box<dyn std::any::Any> = Box::new(ctx_b);
    let ctx_d = ctx_a.downcast_ref::<CtxFnsc>();
    let ctx_f: &Box<dyn Fn(String)> =
        ctx_d.unwrap();
    ctx_f(ctx_s);
}
