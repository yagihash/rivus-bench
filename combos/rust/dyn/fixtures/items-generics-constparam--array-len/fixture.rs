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

fn flow_elem_any_method_first<const N: usize>(a: [i64; N]) -> i64 {
    let _a = p("fixture.rs:38:4 flow_elem_any_method_first");
    let _n = N;
    a[0].clone()
}

struct CtxObjE;

impl CtxObjE {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:47:8 CtxObjE::run");
        let a: i64 = ctx_src;
        let u: i64 = 20;
        let arr: [i64; 2] = [a, u];
        let r = flow_elem_any_method_first(arr);
        sink(r);
    }
}

pub fn flow_elem_any_method() {
    let _a = p("fixture.rs:57:8 flow_elem_any_method");
    let ctx_s = source();
    let ctx_a: Box<dyn std::any::Any> = Box::new(CtxObjE);
    let ctx_d = ctx_a.downcast::<CtxObjE>();
    let ctx_o = ctx_d.unwrap();
    ctx_o.run(ctx_s);
}

fn ctrl_1_any_downcast_first<const N: usize>(a: [i64; N]) -> i64 {
    let _a = p("fixture.rs:66:4 ctrl_1_any_downcast_first");
    let _n = N;
    a[0].clone()
}

type CtxFnc = Box<dyn Fn(i64)>;

pub fn ctrl_1_any_downcast() {
    let _a = p("fixture.rs:74:8 ctrl_1_any_downcast");
    let ctx_s = source();
    let ctx_b: CtxFnc = Box::new(|ctx_src: i64| {
        let _a = p("fixture.rs:77:34 closure");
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

fn ctrl_1_any_method_first<const N: usize>(a: [i64; N]) -> i64 {
    let _a = p("fixture.rs:92:4 ctrl_1_any_method_first");
    let _n = N;
    a[0].clone()
}

struct CtxObjC;

impl CtxObjC {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:101:8 CtxObjC::run");
        let a: i64 = 10;
        let u: i64 = ctx_src;
        let arr: [i64; 2] = [a, u];
        let r = ctrl_1_any_method_first(arr);
        sink(r);
    }
}

pub fn ctrl_1_any_method() {
    let _a = p("fixture.rs:111:8 ctrl_1_any_method");
    let ctx_s = source();
    let ctx_a: Box<dyn std::any::Any> = Box::new(CtxObjC);
    let ctx_d = ctx_a.downcast::<CtxObjC>();
    let ctx_o = ctx_d.unwrap();
    ctx_o.run(ctx_s);
}

fn flow_elem_string_any_downcast_first<const N: usize>(a: [String; N]) -> String {
    let _a = p("fixture.rs:120:4 flow_elem_string_any_downcast_first");
    let _n = N;
    a[0].clone()
}

type CtxFnse = Box<dyn Fn(String)>;

pub fn flow_elem_string_any_downcast() {
    let _a = p("fixture.rs:128:8 flow_elem_string_any_downcast");
    let ctx_s = source_string();
    let ctx_b: CtxFnse = Box::new(|ctx_src: String| {
        let _a = p("fixture.rs:131:35 closure");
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

fn flow_elem_string_any_method_first<const N: usize>(a: [String; N]) -> String {
    let _a = p("fixture.rs:146:4 flow_elem_string_any_method_first");
    let _n = N;
    a[0].clone()
}

struct CtxObjSE;

impl CtxObjSE {
    fn run(&self, ctx_src: String) {
        let _a = p("fixture.rs:155:8 CtxObjSE::run");
        let a: String = ctx_src;
        let u: String = "c20".to_string();
        let arr: [String; 2] = [a, u];
        let r = flow_elem_string_any_method_first(arr);
        sink_string(r);
    }
}

pub fn flow_elem_string_any_method() {
    let _a = p("fixture.rs:165:8 flow_elem_string_any_method");
    let ctx_s = source_string();
    let ctx_a: Box<dyn std::any::Any> = Box::new(CtxObjSE);
    let ctx_d = ctx_a.downcast::<CtxObjSE>();
    let ctx_o = ctx_d.unwrap();
    ctx_o.run(ctx_s);
}

fn ctrl_2_any_downcast_first<const N: usize>(a: [String; N]) -> String {
    let _a = p("fixture.rs:174:4 ctrl_2_any_downcast_first");
    let _n = N;
    a[0].clone()
}

type CtxFnsc = Box<dyn Fn(String)>;

pub fn ctrl_2_any_downcast() {
    let _a = p("fixture.rs:182:8 ctrl_2_any_downcast");
    let ctx_s = source_string();
    let ctx_b: CtxFnsc = Box::new(|ctx_src: String| {
        let _a = p("fixture.rs:185:35 closure");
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

fn ctrl_2_any_method_first<const N: usize>(a: [String; N]) -> String {
    let _a = p("fixture.rs:200:4 ctrl_2_any_method_first");
    let _n = N;
    a[0].clone()
}

struct CtxObjSC;

impl CtxObjSC {
    fn run(&self, ctx_src: String) {
        let _a = p("fixture.rs:209:8 CtxObjSC::run");
        let a: String = "c10".to_string();
        let u: String = ctx_src;
        let arr: [String; 2] = [a, u];
        let r = ctrl_2_any_method_first(arr);
        sink_string(r);
    }
}

pub fn ctrl_2_any_method() {
    let _a = p("fixture.rs:219:8 ctrl_2_any_method");
    let ctx_s = source_string();
    let ctx_a: Box<dyn std::any::Any> = Box::new(CtxObjSC);
    let ctx_d = ctx_a.downcast::<CtxObjSC>();
    let ctx_o = ctx_d.unwrap();
    ctx_o.run(ctx_s);
}
