use crate::rt::{p, t};

pub fn fixture() {
    let _a = p("fixture.rs:3:8 fixture");
    t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{sink, sink_string, source, source_string};

#[macro_export]
macro_rules! flow_macro_export_arg_any_downcast_exp {
    ($e:expr) => { $e };
}

type CtxFne = Box<dyn Fn(i64)>;

pub fn flow_macro_export_arg_any_downcast() {
    let _a = p("fixture.rs:19:8 flow_macro_export_arg_any_downcast");
    let ctx_s = source();
    let ctx_b: CtxFne = Box::new(|ctx_src: i64| {
        let _a = p("fixture.rs:22:34 closure");
        let x: i64 = ctx_src;
        let y: i64 = 20;
        let other = crate::flow_macro_export_arg_any_downcast_exp!(y);
        let r = crate::flow_macro_export_arg_any_downcast_exp!(x);
        sink(r);
    });
    let ctx_a: Box<dyn std::any::Any> = Box::new(ctx_b);
    let ctx_d = ctx_a.downcast_ref::<CtxFne>();
    let ctx_f: &Box<dyn Fn(i64)> =
        ctx_d.unwrap();
    ctx_f(ctx_s);
}

#[macro_export]
macro_rules! flow_macro_export_arg_any_method_exp {
    ($e:expr) => { $e };
}

struct CtxObjE;

impl CtxObjE {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:45:8 CtxObjE::run");
        let x: i64 = ctx_src;
        let y: i64 = 20;
        let other = crate::flow_macro_export_arg_any_method_exp!(y);
        let r = crate::flow_macro_export_arg_any_method_exp!(x);
        sink(r);
    }
}

pub fn flow_macro_export_arg_any_method() {
    let _a = p("fixture.rs:55:8 flow_macro_export_arg_any_method");
    let ctx_s = source();
    let ctx_a: Box<dyn std::any::Any> = Box::new(CtxObjE);
    let ctx_d = ctx_a.downcast::<CtxObjE>();
    let ctx_o = ctx_d.unwrap();
    ctx_o.run(ctx_s);
}

#[macro_export]
macro_rules! ctrl_1_any_downcast_exp {
    ($e:expr) => { $e };
}

type CtxFnc = Box<dyn Fn(i64)>;

pub fn ctrl_1_any_downcast() {
    let _a = p("fixture.rs:71:8 ctrl_1_any_downcast");
    let ctx_s = source();
    let ctx_b: CtxFnc = Box::new(|ctx_src: i64| {
        let _a = p("fixture.rs:74:34 closure");
        let x: i64 = 10;
        let y: i64 = ctx_src;
        let other = crate::ctrl_1_any_downcast_exp!(y);
        let r = crate::ctrl_1_any_downcast_exp!(x);
        sink(r);
    });
    let ctx_a: Box<dyn std::any::Any> = Box::new(ctx_b);
    let ctx_d = ctx_a.downcast_ref::<CtxFnc>();
    let ctx_f: &Box<dyn Fn(i64)> =
        ctx_d.unwrap();
    ctx_f(ctx_s);
}

#[macro_export]
macro_rules! ctrl_1_any_method_exp {
    ($e:expr) => { $e };
}

struct CtxObjC;

impl CtxObjC {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:97:8 CtxObjC::run");
        let x: i64 = 10;
        let y: i64 = ctx_src;
        let other = crate::ctrl_1_any_method_exp!(y);
        let r = crate::ctrl_1_any_method_exp!(x);
        sink(r);
    }
}

pub fn ctrl_1_any_method() {
    let _a = p("fixture.rs:107:8 ctrl_1_any_method");
    let ctx_s = source();
    let ctx_a: Box<dyn std::any::Any> = Box::new(CtxObjC);
    let ctx_d = ctx_a.downcast::<CtxObjC>();
    let ctx_o = ctx_d.unwrap();
    ctx_o.run(ctx_s);
}

#[macro_export]
macro_rules! flow_macro_export_arg_string_any_downcast_exp {
    ($e:expr) => { $e };
}

type CtxFnse = Box<dyn Fn(String)>;

pub fn flow_macro_export_arg_string_any_downcast() {
    let _a = p("fixture.rs:123:8 flow_macro_export_arg_string_any_downcast");
    let ctx_s = source_string();
    let ctx_b: CtxFnse = Box::new(|ctx_src: String| {
        let _a = p("fixture.rs:126:35 closure");
        let x: String = ctx_src;
        let y: String = "c20".to_string();
        let other = crate::flow_macro_export_arg_string_any_downcast_exp!(y);
        let r = crate::flow_macro_export_arg_string_any_downcast_exp!(x);
        sink_string(r);
    });
    let ctx_a: Box<dyn std::any::Any> = Box::new(ctx_b);
    let ctx_d = ctx_a.downcast_ref::<CtxFnse>();
    let ctx_f: &Box<dyn Fn(String)> =
        ctx_d.unwrap();
    ctx_f(ctx_s);
}

#[macro_export]
macro_rules! flow_macro_export_arg_string_any_method_exp {
    ($e:expr) => { $e };
}

struct CtxObjSE;

impl CtxObjSE {
    fn run(&self, ctx_src: String) {
        let _a = p("fixture.rs:149:8 CtxObjSE::run");
        let x: String = ctx_src;
        let y: String = "c20".to_string();
        let other = crate::flow_macro_export_arg_string_any_method_exp!(y);
        let r = crate::flow_macro_export_arg_string_any_method_exp!(x);
        sink_string(r);
    }
}

pub fn flow_macro_export_arg_string_any_method() {
    let _a = p("fixture.rs:159:8 flow_macro_export_arg_string_any_method");
    let ctx_s = source_string();
    let ctx_a: Box<dyn std::any::Any> = Box::new(CtxObjSE);
    let ctx_d = ctx_a.downcast::<CtxObjSE>();
    let ctx_o = ctx_d.unwrap();
    ctx_o.run(ctx_s);
}

#[macro_export]
macro_rules! ctrl_2_any_downcast_exp {
    ($e:expr) => { $e };
}

type CtxFnsc = Box<dyn Fn(String)>;

pub fn ctrl_2_any_downcast() {
    let _a = p("fixture.rs:175:8 ctrl_2_any_downcast");
    let ctx_s = source_string();
    let ctx_b: CtxFnsc = Box::new(|ctx_src: String| {
        let _a = p("fixture.rs:178:35 closure");
        let x: String = "c10".to_string();
        let y: String = ctx_src;
        let other = crate::ctrl_2_any_downcast_exp!(y);
        let r = crate::ctrl_2_any_downcast_exp!(x);
        sink_string(r);
    });
    let ctx_a: Box<dyn std::any::Any> = Box::new(ctx_b);
    let ctx_d = ctx_a.downcast_ref::<CtxFnsc>();
    let ctx_f: &Box<dyn Fn(String)> =
        ctx_d.unwrap();
    ctx_f(ctx_s);
}

#[macro_export]
macro_rules! ctrl_2_any_method_exp {
    ($e:expr) => { $e };
}

struct CtxObjSC;

impl CtxObjSC {
    fn run(&self, ctx_src: String) {
        let _a = p("fixture.rs:201:8 CtxObjSC::run");
        let x: String = "c10".to_string();
        let y: String = ctx_src;
        let other = crate::ctrl_2_any_method_exp!(y);
        let r = crate::ctrl_2_any_method_exp!(x);
        sink_string(r);
    }
}

pub fn ctrl_2_any_method() {
    let _a = p("fixture.rs:211:8 ctrl_2_any_method");
    let ctx_s = source_string();
    let ctx_a: Box<dyn std::any::Any> = Box::new(CtxObjSC);
    let ctx_d = ctx_a.downcast::<CtxObjSC>();
    let ctx_o = ctx_d.unwrap();
    ctx_o.run(ctx_s);
}
