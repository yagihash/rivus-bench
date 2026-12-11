use crate::rt::{p, t};

pub fn fixture() {
    let _a = p("fixture.rs:3:8 fixture");
    t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{sink, sink_string, source, source_string};

fn flow_elem_any_downcast_first<const N: usize>(a: [i64; N]) -> i64 {
    let _a = p("fixture.rs:12:4 flow_elem_any_downcast_first");
    let _n = N;
    a[0].clone()
}

type CtxFne = Box<dyn Fn(i64)>;

pub fn flow_elem_any_downcast() {
    let _a = p("fixture.rs:20:8 flow_elem_any_downcast");
    let ctx_s = source();
    let ctx_b: CtxFne = Box::new(|ctx_src: i64| {
        let _a = p("fixture.rs:23:34 closure");
        let a: i64 = ctx_src;
        let u: i64 = 20;
        let arr: [i64; 2] = [a, u];
        let r = flow_elem_any_downcast_first(arr);
        sink(r);
    });
    let ctx_a: Box<dyn std::any::Any> = Box::new(ctx_b);
    let ctx_d = ctx_a.downcast_ref::<CtxFne>();
    let ctx_f: &Box<dyn Fn(i64)> =
        ctx_d.unwrap();
    ctx_f(ctx_s);
}

fn ctrl_1_any_downcast_first<const N: usize>(a: [i64; N]) -> i64 {
    let _a = p("fixture.rs:38:4 ctrl_1_any_downcast_first");
    let _n = N;
    a[0].clone()
}

type CtxFnc = Box<dyn Fn(i64)>;

pub fn ctrl_1_any_downcast() {
    let _a = p("fixture.rs:46:8 ctrl_1_any_downcast");
    let ctx_s = source();
    let ctx_b: CtxFnc = Box::new(|ctx_src: i64| {
        let _a = p("fixture.rs:49:34 closure");
        let a: i64 = 10;
        let u: i64 = ctx_src;
        let arr: [i64; 2] = [a, u];
        let r = ctrl_1_any_downcast_first(arr);
        sink(r);
    });
    let ctx_a: Box<dyn std::any::Any> = Box::new(ctx_b);
    let ctx_d = ctx_a.downcast_ref::<CtxFnc>();
    let ctx_f: &Box<dyn Fn(i64)> =
        ctx_d.unwrap();
    ctx_f(ctx_s);
}

fn flow_elem_string_any_downcast_first<const N: usize>(a: [String; N]) -> String {
    let _a = p("fixture.rs:64:4 flow_elem_string_any_downcast_first");
    let _n = N;
    a[0].clone()
}

type CtxFnse = Box<dyn Fn(String)>;

pub fn flow_elem_string_any_downcast() {
    let _a = p("fixture.rs:72:8 flow_elem_string_any_downcast");
    let ctx_s = source_string();
    let ctx_b: CtxFnse = Box::new(|ctx_src: String| {
        let _a = p("fixture.rs:75:35 closure");
        let a: String = ctx_src;
        let u: String = "c20".to_string();
        let arr: [String; 2] = [a, u];
        let r = flow_elem_string_any_downcast_first(arr);
        sink_string(r);
    });
    let ctx_a: Box<dyn std::any::Any> = Box::new(ctx_b);
    let ctx_d = ctx_a.downcast_ref::<CtxFnse>();
    let ctx_f: &Box<dyn Fn(String)> =
        ctx_d.unwrap();
    ctx_f(ctx_s);
}

fn ctrl_2_any_downcast_first<const N: usize>(a: [String; N]) -> String {
    let _a = p("fixture.rs:90:4 ctrl_2_any_downcast_first");
    let _n = N;
    a[0].clone()
}

type CtxFnsc = Box<dyn Fn(String)>;

pub fn ctrl_2_any_downcast() {
    let _a = p("fixture.rs:98:8 ctrl_2_any_downcast");
    let ctx_s = source_string();
    let ctx_b: CtxFnsc = Box::new(|ctx_src: String| {
        let _a = p("fixture.rs:101:35 closure");
        let a: String = "c10".to_string();
        let u: String = ctx_src;
        let arr: [String; 2] = [a, u];
        let r = ctrl_2_any_downcast_first(arr);
        sink_string(r);
    });
    let ctx_a: Box<dyn std::any::Any> = Box::new(ctx_b);
    let ctx_d = ctx_a.downcast_ref::<CtxFnsc>();
    let ctx_f: &Box<dyn Fn(String)> =
        ctx_d.unwrap();
    ctx_f(ctx_s);
}
