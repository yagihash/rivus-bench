use crate::rt::{p, t};

pub fn fixture() {
    let _a = p("fixture.rs:3:8 fixture");
    t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{sink, sink_string, source, source_string};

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

type CtxFne = Box<dyn Fn(i64)>;

pub fn flow_arg_any_downcast() {
    let _a = p("fixture.rs:30:8 flow_arg_any_downcast");
    let ctx_s = source();
    let ctx_b: CtxFne = Box::new(|ctx_src: i64| {
        let _a = p("fixture.rs:33:34 closure");
        let a: i64 = ctx_src;
        let u: i64 = 20;
        let fut = flow_arg_any_downcast_id(a);
        let r = flow_arg_any_downcast_run(fut);
        sink(r);
    });
    let ctx_a: Box<dyn std::any::Any> = Box::new(ctx_b);
    let ctx_d = ctx_a.downcast_ref::<CtxFne>();
    let ctx_f: &Box<dyn Fn(i64)> =
        ctx_d.unwrap();
    ctx_f(ctx_s);
}

async fn ctrl_1_any_downcast_id(a: i64) -> i64 { a }

fn ctrl_1_any_downcast_run<F: std::future::Future>(f: F) -> F::Output {
    let _a = p("fixture.rs:50:4 ctrl_1_any_downcast_run");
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

type CtxFnc = Box<dyn Fn(i64)>;

pub fn ctrl_1_any_downcast() {
    let _a = p("fixture.rs:66:8 ctrl_1_any_downcast");
    let ctx_s = source();
    let ctx_b: CtxFnc = Box::new(|ctx_src: i64| {
        let _a = p("fixture.rs:69:34 closure");
        let a: i64 = 10;
        let u: i64 = ctx_src;
        let fut = ctrl_1_any_downcast_id(a);
        let r = ctrl_1_any_downcast_run(fut);
        sink(r);
    });
    let ctx_a: Box<dyn std::any::Any> = Box::new(ctx_b);
    let ctx_d = ctx_a.downcast_ref::<CtxFnc>();
    let ctx_f: &Box<dyn Fn(i64)> =
        ctx_d.unwrap();
    ctx_f(ctx_s);
}

async fn flow_arg_string_any_downcast_id(a: String) -> String { a }

fn flow_arg_string_any_downcast_run<F: std::future::Future>(f: F) -> F::Output {
    let _a = p("fixture.rs:86:4 flow_arg_string_any_downcast_run");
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

type CtxFnse = Box<dyn Fn(String)>;

pub fn flow_arg_string_any_downcast() {
    let _a = p("fixture.rs:102:8 flow_arg_string_any_downcast");
    let ctx_s = source_string();
    let ctx_b: CtxFnse = Box::new(|ctx_src: String| {
        let _a = p("fixture.rs:105:35 closure");
        let a: String = ctx_src;
        let u: String = "c20".to_string();
        let fut = flow_arg_string_any_downcast_id(a);
        let r = flow_arg_string_any_downcast_run(fut);
        sink_string(r);
    });
    let ctx_a: Box<dyn std::any::Any> = Box::new(ctx_b);
    let ctx_d = ctx_a.downcast_ref::<CtxFnse>();
    let ctx_f: &Box<dyn Fn(String)> =
        ctx_d.unwrap();
    ctx_f(ctx_s);
}

async fn ctrl_2_any_downcast_id(a: String) -> String { a }

fn ctrl_2_any_downcast_run<F: std::future::Future>(f: F) -> F::Output {
    let _a = p("fixture.rs:122:4 ctrl_2_any_downcast_run");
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

type CtxFnsc = Box<dyn Fn(String)>;

pub fn ctrl_2_any_downcast() {
    let _a = p("fixture.rs:138:8 ctrl_2_any_downcast");
    let ctx_s = source_string();
    let ctx_b: CtxFnsc = Box::new(|ctx_src: String| {
        let _a = p("fixture.rs:141:35 closure");
        let a: String = "c10".to_string();
        let u: String = ctx_src;
        let fut = ctrl_2_any_downcast_id(a);
        let r = ctrl_2_any_downcast_run(fut);
        sink_string(r);
    });
    let ctx_a: Box<dyn std::any::Any> = Box::new(ctx_b);
    let ctx_d = ctx_a.downcast_ref::<CtxFnsc>();
    let ctx_f: &Box<dyn Fn(String)> =
        ctx_d.unwrap();
    ctx_f(ctx_s);
}
