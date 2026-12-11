use crate::rt::{p, t};

pub fn fixture() {
    let _a = p("fixture.rs:3:8 fixture");
    t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{sink, sink_string, source, source_string};

type CtxFne = Box<dyn Fn(i64)>;

pub fn flow_arg_any_downcast() {
    let _a = p("fixture.rs:14:8 flow_arg_any_downcast");
    let ctx_s = source();
    let ctx_b: CtxFne = Box::new(|ctx_src: i64| {
        let _a = p("fixture.rs:17:34 closure");
        fn ov_first<T>(a: T, _b: T) -> T {
            let _a = p("fixture.rs:19:12 ov_first");
            a
        }
        let a: i64 = ctx_src;
        let b: i64 = 20;
        let apply = |f: fn(i64, i64) -> i64, x: i64, y: i64| {
            let _a = p("fixture.rs:25:21 closure");
            f(x, y)
        };
        let r = apply(ov_first, a, b);
        sink(r);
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
        let _a = p("fixture.rs:42:8 CtxObjE::run");
        fn ov_first<T>(a: T, _b: T) -> T {
            let _a = p("fixture.rs:44:12 ov_first");
            a
        }
        let a: i64 = ctx_src;
        let b: i64 = 20;
        let apply = |f: fn(i64, i64) -> i64, x: i64, y: i64| {
            let _a = p("fixture.rs:50:21 closure");
            f(x, y)
        };
        let r = apply(ov_first, a, b);
        sink(r);
    }
}

pub fn flow_arg_any_method() {
    let _a = p("fixture.rs:59:8 flow_arg_any_method");
    let ctx_s = source();
    let ctx_a: Box<dyn std::any::Any> = Box::new(CtxObjE);
    let ctx_d = ctx_a.downcast::<CtxObjE>();
    let ctx_o = ctx_d.unwrap();
    ctx_o.run(ctx_s);
}

type CtxFnc = Box<dyn Fn(i64)>;

pub fn ctrl_1_any_downcast() {
    let _a = p("fixture.rs:70:8 ctrl_1_any_downcast");
    let ctx_s = source();
    let ctx_b: CtxFnc = Box::new(|ctx_src: i64| {
        let _a = p("fixture.rs:73:34 closure");
        fn ov_first<T>(a: T, _b: T) -> T {
            let _a = p("fixture.rs:75:12 ov_first");
            a
        }
        let a: i64 = 10;
        let b: i64 = ctx_src;
        let apply = |f: fn(i64, i64) -> i64, x: i64, y: i64| {
            let _a = p("fixture.rs:81:21 closure");
            f(x, y)
        };
        let r = apply(ov_first, a, b);
        sink(r);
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
        let _a = p("fixture.rs:98:8 CtxObjC::run");
        fn ov_first<T>(a: T, _b: T) -> T {
            let _a = p("fixture.rs:100:12 ov_first");
            a
        }
        let a: i64 = 10;
        let b: i64 = ctx_src;
        let apply = |f: fn(i64, i64) -> i64, x: i64, y: i64| {
            let _a = p("fixture.rs:106:21 closure");
            f(x, y)
        };
        let r = apply(ov_first, a, b);
        sink(r);
    }
}

pub fn ctrl_1_any_method() {
    let _a = p("fixture.rs:115:8 ctrl_1_any_method");
    let ctx_s = source();
    let ctx_a: Box<dyn std::any::Any> = Box::new(CtxObjC);
    let ctx_d = ctx_a.downcast::<CtxObjC>();
    let ctx_o = ctx_d.unwrap();
    ctx_o.run(ctx_s);
}

type CtxFnse = Box<dyn Fn(String)>;

pub fn flow_arg_string_any_downcast() {
    let _a = p("fixture.rs:126:8 flow_arg_string_any_downcast");
    let ctx_s = source_string();
    let ctx_b: CtxFnse = Box::new(|ctx_src: String| {
        let _a = p("fixture.rs:129:35 closure");
        fn ov_first<T>(a: T, _b: T) -> T {
            let _a = p("fixture.rs:131:12 ov_first");
            a
        }
        let a: String = ctx_src;
        let b: String = "c20".to_string();
        let apply = |f: fn(String, String) -> String, x: String, y: String| {
            let _a = p("fixture.rs:137:21 closure");
            f(x, y)
        };
        let r = apply(ov_first, a, b);
        sink_string(r);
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
        let _a = p("fixture.rs:154:8 CtxObjSE::run");
        fn ov_first<T>(a: T, _b: T) -> T {
            let _a = p("fixture.rs:156:12 ov_first");
            a
        }
        let a: String = ctx_src;
        let b: String = "c20".to_string();
        let apply = |f: fn(String, String) -> String, x: String, y: String| {
            let _a = p("fixture.rs:162:21 closure");
            f(x, y)
        };
        let r = apply(ov_first, a, b);
        sink_string(r);
    }
}

pub fn flow_arg_string_any_method() {
    let _a = p("fixture.rs:171:8 flow_arg_string_any_method");
    let ctx_s = source_string();
    let ctx_a: Box<dyn std::any::Any> = Box::new(CtxObjSE);
    let ctx_d = ctx_a.downcast::<CtxObjSE>();
    let ctx_o = ctx_d.unwrap();
    ctx_o.run(ctx_s);
}

type CtxFnsc = Box<dyn Fn(String)>;

pub fn ctrl_2_any_downcast() {
    let _a = p("fixture.rs:182:8 ctrl_2_any_downcast");
    let ctx_s = source_string();
    let ctx_b: CtxFnsc = Box::new(|ctx_src: String| {
        let _a = p("fixture.rs:185:35 closure");
        fn ov_first<T>(a: T, _b: T) -> T {
            let _a = p("fixture.rs:187:12 ov_first");
            a
        }
        let a: String = "c10".to_string();
        let b: String = ctx_src;
        let apply = |f: fn(String, String) -> String, x: String, y: String| {
            let _a = p("fixture.rs:193:21 closure");
            f(x, y)
        };
        let r = apply(ov_first, a, b);
        sink_string(r);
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
        let _a = p("fixture.rs:210:8 CtxObjSC::run");
        fn ov_first<T>(a: T, _b: T) -> T {
            let _a = p("fixture.rs:212:12 ov_first");
            a
        }
        let a: String = "c10".to_string();
        let b: String = ctx_src;
        let apply = |f: fn(String, String) -> String, x: String, y: String| {
            let _a = p("fixture.rs:218:21 closure");
            f(x, y)
        };
        let r = apply(ov_first, a, b);
        sink_string(r);
    }
}

pub fn ctrl_2_any_method() {
    let _a = p("fixture.rs:227:8 ctrl_2_any_method");
    let ctx_s = source_string();
    let ctx_a: Box<dyn std::any::Any> = Box::new(CtxObjSC);
    let ctx_d = ctx_a.downcast::<CtxObjSC>();
    let ctx_o = ctx_d.unwrap();
    ctx_o.run(ctx_s);
}
