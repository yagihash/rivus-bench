use crate::rt::{p, t};

pub fn fixture() {
    let _a = p("fixture.rs:3:8 fixture");
    t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{sink, sink_string, source, source_string};

type CtxFne = Box<dyn Fn(i64)>;

pub fn flow_slice_first_any_downcast() {
    let _a = p("fixture.rs:14:8 flow_slice_first_any_downcast");
    let ctx_s = source();
    let ctx_b: CtxFne = Box::new(|ctx_src: i64| {
        let _a = p("fixture.rs:17:34 closure");
        let a: i64 = ctx_src;
        let b: i64 = 20;
        let arr: [i64; 2] = [a, b];
        let _u: i64 = 30;
        let [p, q] = arr;
        let z: i64 = p + &q;
        sink(z);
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
        let _a = p("fixture.rs:37:8 CtxObjE::run");
        let a: i64 = ctx_src;
        let b: i64 = 20;
        let arr: [i64; 2] = [a, b];
        let _u: i64 = 30;
        let [p, q] = arr;
        let z: i64 = p + &q;
        sink(z);
    }
}

pub fn flow_slice_first_any_method() {
    let _a = p("fixture.rs:49:8 flow_slice_first_any_method");
    let ctx_s = source();
    let ctx_a: Box<dyn std::any::Any> = Box::new(CtxObjE);
    let ctx_d = ctx_a.downcast::<CtxObjE>();
    let ctx_o = ctx_d.unwrap();
    ctx_o.run(ctx_s);
}

type CtxFnc = Box<dyn Fn(i64)>;

pub fn ctrl_1_any_downcast() {
    let _a = p("fixture.rs:60:8 ctrl_1_any_downcast");
    let ctx_s = source();
    let ctx_b: CtxFnc = Box::new(|ctx_src: i64| {
        let _a = p("fixture.rs:63:34 closure");
        let a: i64 = 10;
        let b: i64 = 20;
        let arr: [i64; 2] = [a, b];
        let _u: i64 = ctx_src;
        let [p, q] = arr;
        let z: i64 = p + &q;
        sink(z);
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
        let _a = p("fixture.rs:83:8 CtxObjC::run");
        let a: i64 = 10;
        let b: i64 = 20;
        let arr: [i64; 2] = [a, b];
        let _u: i64 = ctx_src;
        let [p, q] = arr;
        let z: i64 = p + &q;
        sink(z);
    }
}

pub fn ctrl_1_any_method() {
    let _a = p("fixture.rs:95:8 ctrl_1_any_method");
    let ctx_s = source();
    let ctx_a: Box<dyn std::any::Any> = Box::new(CtxObjC);
    let ctx_d = ctx_a.downcast::<CtxObjC>();
    let ctx_o = ctx_d.unwrap();
    ctx_o.run(ctx_s);
}

type CtxFnse = Box<dyn Fn(String)>;

pub fn flow_slice_first_string_any_downcast() {
    let _a = p("fixture.rs:106:8 flow_slice_first_string_any_downcast");
    let ctx_s = source_string();
    let ctx_b: CtxFnse = Box::new(|ctx_src: String| {
        let _a = p("fixture.rs:109:35 closure");
        let a: String = ctx_src;
        let b: String = "c20".to_string();
        let arr: [String; 2] = [a, b];
        let _u: String = "c30".to_string();
        let [p, q] = arr;
        let z: String = p + &q;
        sink_string(z);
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
        let _a = p("fixture.rs:129:8 CtxObjSE::run");
        let a: String = ctx_src;
        let b: String = "c20".to_string();
        let arr: [String; 2] = [a, b];
        let _u: String = "c30".to_string();
        let [p, q] = arr;
        let z: String = p + &q;
        sink_string(z);
    }
}

pub fn flow_slice_first_string_any_method() {
    let _a = p("fixture.rs:141:8 flow_slice_first_string_any_method");
    let ctx_s = source_string();
    let ctx_a: Box<dyn std::any::Any> = Box::new(CtxObjSE);
    let ctx_d = ctx_a.downcast::<CtxObjSE>();
    let ctx_o = ctx_d.unwrap();
    ctx_o.run(ctx_s);
}

type CtxFnsc = Box<dyn Fn(String)>;

pub fn ctrl_2_any_downcast() {
    let _a = p("fixture.rs:152:8 ctrl_2_any_downcast");
    let ctx_s = source_string();
    let ctx_b: CtxFnsc = Box::new(|ctx_src: String| {
        let _a = p("fixture.rs:155:35 closure");
        let a: String = "c10".to_string();
        let b: String = "c20".to_string();
        let arr: [String; 2] = [a, b];
        let _u: String = ctx_src;
        let [p, q] = arr;
        let z: String = p + &q;
        sink_string(z);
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
        let _a = p("fixture.rs:175:8 CtxObjSC::run");
        let a: String = "c10".to_string();
        let b: String = "c20".to_string();
        let arr: [String; 2] = [a, b];
        let _u: String = ctx_src;
        let [p, q] = arr;
        let z: String = p + &q;
        sink_string(z);
    }
}

pub fn ctrl_2_any_method() {
    let _a = p("fixture.rs:187:8 ctrl_2_any_method");
    let ctx_s = source_string();
    let ctx_a: Box<dyn std::any::Any> = Box::new(CtxObjSC);
    let ctx_d = ctx_a.downcast::<CtxObjSC>();
    let ctx_o = ctx_d.unwrap();
    ctx_o.run(ctx_s);
}
