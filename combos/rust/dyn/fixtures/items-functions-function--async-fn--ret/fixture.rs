use crate::rt::{p, t};

pub fn fixture() {
    let _a = p("fixture.rs:3:8 fixture");
    t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{sink, source};

async fn flow_arg_any_downcast_id(a: i64) -> i64 { a }

fn flow_arg_any_downcast_run<F: std::future::Future>(f: F) -> F::Output {
    let _a = p("fixture.rs:14:4 flow_arg_any_downcast_run");
    let mut f = Box::pin(f);
    let waker = std::task::Waker::noop();
    let mut cx = std::task::Context::from_waker(waker);
    loop {
        let pinned = f.as_mut();
        let step = pinned.poll(&mut cx);
        if let std::task::Poll::Ready(v) = step {
            return v;
        }
    }
}

type CtxFne = Box<dyn Fn(i64) -> i64>;

pub fn flow_arg_any_downcast() {
    let _a = p("fixture.rs:30:8 flow_arg_any_downcast");
    let ctx_s = source();
    let ctx_b: CtxFne = Box::new(|ctx_src: i64| -> i64 {
        let _a = p("fixture.rs:33:34 closure");
        let a: i64 = ctx_src;
        let u: i64 = 20;
        let fut = flow_arg_any_downcast_id(a);
        let r = flow_arg_any_downcast_run(fut);
        r
    });
    let ctx_a: Box<dyn std::any::Any> = Box::new(ctx_b);
    let ctx_d = ctx_a.downcast_ref::<CtxFne>();
    let ctx_f: &Box<dyn Fn(i64) -> i64> =
        ctx_d.unwrap();
    let ctx_r = ctx_f(ctx_s);
    sink(ctx_r);
}

async fn flow_arg_any_method_id(a: i64) -> i64 { a }

fn flow_arg_any_method_run<F: std::future::Future>(f: F) -> F::Output {
    let _a = p("fixture.rs:51:4 flow_arg_any_method_run");
    let mut f = Box::pin(f);
    let waker = std::task::Waker::noop();
    let mut cx = std::task::Context::from_waker(waker);
    loop {
        let pinned = f.as_mut();
        let step = pinned.poll(&mut cx);
        if let std::task::Poll::Ready(v) = step {
            return v;
        }
    }
}

struct CtxObjE;

impl CtxObjE {
    fn run(&self, ctx_src: i64) -> i64 {
        let _a = p("fixture.rs:68:8 CtxObjE::run");
        let a: i64 = ctx_src;
        let u: i64 = 20;
        let fut = flow_arg_any_method_id(a);
        let r = flow_arg_any_method_run(fut);
        r
    }
}

pub fn flow_arg_any_method() {
    let _a = p("fixture.rs:78:8 flow_arg_any_method");
    let ctx_s = source();
    let ctx_a: Box<dyn std::any::Any> = Box::new(CtxObjE);
    let ctx_d = ctx_a.downcast::<CtxObjE>();
    let ctx_o = ctx_d.unwrap();
    let ctx_r = ctx_o.run(ctx_s);
    sink(ctx_r);
}

async fn ctrl_1_any_downcast_id(a: i64) -> i64 { a }

fn ctrl_1_any_downcast_run<F: std::future::Future>(f: F) -> F::Output {
    let _a = p("fixture.rs:90:4 ctrl_1_any_downcast_run");
    let mut f = Box::pin(f);
    let waker = std::task::Waker::noop();
    let mut cx = std::task::Context::from_waker(waker);
    loop {
        let pinned = f.as_mut();
        let step = pinned.poll(&mut cx);
        if let std::task::Poll::Ready(v) = step {
            return v;
        }
    }
}

type CtxFnc = Box<dyn Fn(i64) -> i64>;

pub fn ctrl_1_any_downcast() {
    let _a = p("fixture.rs:106:8 ctrl_1_any_downcast");
    let ctx_s = source();
    let ctx_b: CtxFnc = Box::new(|ctx_src: i64| -> i64 {
        let _a = p("fixture.rs:109:34 closure");
        let a: i64 = 10;
        let u: i64 = ctx_src;
        let fut = ctrl_1_any_downcast_id(a);
        let r = ctrl_1_any_downcast_run(fut);
        r
    });
    let ctx_a: Box<dyn std::any::Any> = Box::new(ctx_b);
    let ctx_d = ctx_a.downcast_ref::<CtxFnc>();
    let ctx_f: &Box<dyn Fn(i64) -> i64> =
        ctx_d.unwrap();
    let ctx_r = ctx_f(ctx_s);
    sink(ctx_r);
}

async fn ctrl_1_any_method_id(a: i64) -> i64 { a }

fn ctrl_1_any_method_run<F: std::future::Future>(f: F) -> F::Output {
    let _a = p("fixture.rs:127:4 ctrl_1_any_method_run");
    let mut f = Box::pin(f);
    let waker = std::task::Waker::noop();
    let mut cx = std::task::Context::from_waker(waker);
    loop {
        let pinned = f.as_mut();
        let step = pinned.poll(&mut cx);
        if let std::task::Poll::Ready(v) = step {
            return v;
        }
    }
}

struct CtxObjC;

impl CtxObjC {
    fn run(&self, ctx_src: i64) -> i64 {
        let _a = p("fixture.rs:144:8 CtxObjC::run");
        let a: i64 = 10;
        let u: i64 = ctx_src;
        let fut = ctrl_1_any_method_id(a);
        let r = ctrl_1_any_method_run(fut);
        r
    }
}

pub fn ctrl_1_any_method() {
    let _a = p("fixture.rs:154:8 ctrl_1_any_method");
    let ctx_s = source();
    let ctx_a: Box<dyn std::any::Any> = Box::new(CtxObjC);
    let ctx_d = ctx_a.downcast::<CtxObjC>();
    let ctx_o = ctx_d.unwrap();
    let ctx_r = ctx_o.run(ctx_s);
    sink(ctx_r);
}
