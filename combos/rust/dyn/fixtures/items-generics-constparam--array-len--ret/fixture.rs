use crate::rt::{p, t};

pub fn fixture() {
    let _a = p("fixture.rs:3:8 fixture");
    t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{sink, source};

fn flow_elem_any_downcast_first<const N: usize>(a: [i64; N]) -> i64 {
    let _a = p("fixture.rs:12:4 flow_elem_any_downcast_first");
    let _n = N;
    a[0].clone()
}

type CtxFne = Box<dyn Fn(i64) -> i64>;

pub fn flow_elem_any_downcast() {
    let _a = p("fixture.rs:20:8 flow_elem_any_downcast");
    let ctx_s = source();
    let ctx_b: CtxFne = Box::new(|ctx_src: i64| -> i64 {
        let _a = p("fixture.rs:23:34 closure");
        let a: i64 = ctx_src;
        let u: i64 = 20;
        let arr: [i64; 2] = [a, u];
        let r = flow_elem_any_downcast_first(arr);
        r
    });
    let ctx_a: Box<dyn std::any::Any> = Box::new(ctx_b);
    let ctx_d = ctx_a.downcast_ref::<CtxFne>();
    let ctx_f: &Box<dyn Fn(i64) -> i64> =
        ctx_d.unwrap();
    let ctx_r = ctx_f(ctx_s);
    sink(ctx_r);
}

fn flow_elem_any_method_first<const N: usize>(a: [i64; N]) -> i64 {
    let _a = p("fixture.rs:39:4 flow_elem_any_method_first");
    let _n = N;
    a[0].clone()
}

struct CtxObjE;

impl CtxObjE {
    fn run(&self, ctx_src: i64) -> i64 {
        let _a = p("fixture.rs:48:8 CtxObjE::run");
        let a: i64 = ctx_src;
        let u: i64 = 20;
        let arr: [i64; 2] = [a, u];
        let r = flow_elem_any_method_first(arr);
        r
    }
}

pub fn flow_elem_any_method() {
    let _a = p("fixture.rs:58:8 flow_elem_any_method");
    let ctx_s = source();
    let ctx_a: Box<dyn std::any::Any> = Box::new(CtxObjE);
    let ctx_d = ctx_a.downcast::<CtxObjE>();
    let ctx_o = ctx_d.unwrap();
    let ctx_r = ctx_o.run(ctx_s);
    sink(ctx_r);
}

fn ctrl_1_any_downcast_first<const N: usize>(a: [i64; N]) -> i64 {
    let _a = p("fixture.rs:68:4 ctrl_1_any_downcast_first");
    let _n = N;
    a[0].clone()
}

type CtxFnc = Box<dyn Fn(i64) -> i64>;

pub fn ctrl_1_any_downcast() {
    let _a = p("fixture.rs:76:8 ctrl_1_any_downcast");
    let ctx_s = source();
    let ctx_b: CtxFnc = Box::new(|ctx_src: i64| -> i64 {
        let _a = p("fixture.rs:79:34 closure");
        let a: i64 = 10;
        let u: i64 = ctx_src;
        let arr: [i64; 2] = [a, u];
        let r = ctrl_1_any_downcast_first(arr);
        r
    });
    let ctx_a: Box<dyn std::any::Any> = Box::new(ctx_b);
    let ctx_d = ctx_a.downcast_ref::<CtxFnc>();
    let ctx_f: &Box<dyn Fn(i64) -> i64> =
        ctx_d.unwrap();
    let ctx_r = ctx_f(ctx_s);
    sink(ctx_r);
}

fn ctrl_1_any_method_first<const N: usize>(a: [i64; N]) -> i64 {
    let _a = p("fixture.rs:95:4 ctrl_1_any_method_first");
    let _n = N;
    a[0].clone()
}

struct CtxObjC;

impl CtxObjC {
    fn run(&self, ctx_src: i64) -> i64 {
        let _a = p("fixture.rs:104:8 CtxObjC::run");
        let a: i64 = 10;
        let u: i64 = ctx_src;
        let arr: [i64; 2] = [a, u];
        let r = ctrl_1_any_method_first(arr);
        r
    }
}

pub fn ctrl_1_any_method() {
    let _a = p("fixture.rs:114:8 ctrl_1_any_method");
    let ctx_s = source();
    let ctx_a: Box<dyn std::any::Any> = Box::new(CtxObjC);
    let ctx_d = ctx_a.downcast::<CtxObjC>();
    let ctx_o = ctx_d.unwrap();
    let ctx_r = ctx_o.run(ctx_s);
    sink(ctx_r);
}
