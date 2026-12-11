use crate::rt::{p, t};

pub fn fixture() {
    let _a = p("fixture.rs:3:8 fixture");
    t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{sink, sink_string, source, source_string};

type CtxFne = Box<dyn Fn(i64)>;

pub fn flow_hygiene_arg_any_downcast() {
    let _a = p("fixture.rs:14:8 flow_hygiene_arg_any_downcast");
    let ctx_s = source();
    let ctx_b: CtxFne = Box::new(|ctx_src: i64| {
        let _a = p("fixture.rs:17:34 closure");
        macro_rules! shadow {
            ($e:expr, $skip:expr) => { { let x = -5; $e + &x } };
        }
        macro_rules! make {
            ($i:ident, $v:expr) => { let $i = $v; };
        }
        let x: i64 = ctx_src;
        let u: i64 = 30;
        let r = shadow!(x, u);
        make!(y, 20);
        sink(r + &y);
    });
    let ctx_a: Box<dyn std::any::Any> = Box::new(ctx_b);
    let ctx_d = ctx_a.downcast_ref::<CtxFne>();
    let ctx_f: &Box<dyn Fn(i64)> =
        ctx_d.unwrap();
    ctx_f(ctx_s);
}

type CtxFnc = Box<dyn Fn(i64)>;

pub fn ctrl_1_any_downcast() {
    let _a = p("fixture.rs:40:8 ctrl_1_any_downcast");
    let ctx_s = source();
    let ctx_b: CtxFnc = Box::new(|ctx_src: i64| {
        let _a = p("fixture.rs:43:34 closure");
        macro_rules! shadow {
            ($e:expr, $skip:expr) => { { let x = -5; $e + &x } };
        }
        macro_rules! make {
            ($i:ident, $v:expr) => { let $i = $v; };
        }
        let x: i64 = 10;
        let u: i64 = ctx_src;
        let r = shadow!(x, u);
        make!(y, 20);
        sink(r + &y);
    });
    let ctx_a: Box<dyn std::any::Any> = Box::new(ctx_b);
    let ctx_d = ctx_a.downcast_ref::<CtxFnc>();
    let ctx_f: &Box<dyn Fn(i64)> =
        ctx_d.unwrap();
    ctx_f(ctx_s);
}

type CtxFnse = Box<dyn Fn(String)>;

pub fn flow_hygiene_arg_string_any_downcast() {
    let _a = p("fixture.rs:66:8 flow_hygiene_arg_string_any_downcast");
    let ctx_s = source_string();
    let ctx_b: CtxFnse = Box::new(|ctx_src: String| {
        let _a = p("fixture.rs:69:35 closure");
        macro_rules! shadow {
            ($e:expr, $skip:expr) => { { let x = "mark".to_string(); $e + &x } };
        }
        macro_rules! make {
            ($i:ident, $v:expr) => { let $i = $v; };
        }
        let x: String = ctx_src;
        let u: String = "c30".to_string();
        let r = shadow!(x, u);
        make!(y, "c20".to_string());
        sink_string(r + &y);
    });
    let ctx_a: Box<dyn std::any::Any> = Box::new(ctx_b);
    let ctx_d = ctx_a.downcast_ref::<CtxFnse>();
    let ctx_f: &Box<dyn Fn(String)> =
        ctx_d.unwrap();
    ctx_f(ctx_s);
}

type CtxFnsc = Box<dyn Fn(String)>;

pub fn ctrl_2_any_downcast() {
    let _a = p("fixture.rs:92:8 ctrl_2_any_downcast");
    let ctx_s = source_string();
    let ctx_b: CtxFnsc = Box::new(|ctx_src: String| {
        let _a = p("fixture.rs:95:35 closure");
        macro_rules! shadow {
            ($e:expr, $skip:expr) => { { let x = "mark".to_string(); $e + &x } };
        }
        macro_rules! make {
            ($i:ident, $v:expr) => { let $i = $v; };
        }
        let x: String = "c10".to_string();
        let u: String = ctx_src;
        let r = shadow!(x, u);
        make!(y, "c20".to_string());
        sink_string(r + &y);
    });
    let ctx_a: Box<dyn std::any::Any> = Box::new(ctx_b);
    let ctx_d = ctx_a.downcast_ref::<CtxFnsc>();
    let ctx_f: &Box<dyn Fn(String)> =
        ctx_d.unwrap();
    ctx_f(ctx_s);
}
