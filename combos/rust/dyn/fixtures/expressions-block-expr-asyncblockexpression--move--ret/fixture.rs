use crate::rt::{p, t};

pub fn fixture() {
    let _a = p("fixture.rs:3:8 fixture");
    t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{sink, source};

fn flow_move_capture_any_downcast_block_on<F: std::future::Future>(fut: F) -> F::Output {
    let _a = p("fixture.rs:12:4 flow_move_capture_any_downcast_block_on");
    let mut pinned = Box::pin(fut);
    let mut cx = std::task::Context::from_waker(std::task::Waker::noop());
    loop {
        if let std::task::Poll::Ready(v) = std::future::Future::poll(pinned.as_mut(), &mut cx) {
            return v;
        }
    }
}

type CtxFne = Box<dyn Fn(i64) -> i64>;

pub fn flow_move_capture_any_downcast() {
    let _a = p("fixture.rs:25:8 flow_move_capture_any_downcast");
    let ctx_s = source();
    let ctx_b: CtxFne = Box::new(|ctx_src: i64| -> i64 {
        let _a = p("fixture.rs:28:34 closure");
        let mut x: i64 = ctx_src;
        let w: i64 = 20;
        let fut = async move { x.clone() };
        x = w;
        let kept = x;
        let r = flow_move_capture_any_downcast_block_on(fut);
        r
    });
    let ctx_a: Box<dyn std::any::Any> = Box::new(ctx_b);
    let ctx_d = ctx_a.downcast_ref::<CtxFne>();
    let ctx_f: &Box<dyn Fn(i64) -> i64> =
        ctx_d.unwrap();
    let ctx_r = ctx_f(ctx_s);
    sink(ctx_r);
}

fn flow_move_capture_any_method_block_on<F: std::future::Future>(fut: F) -> F::Output {
    let _a = p("fixture.rs:46:4 flow_move_capture_any_method_block_on");
    let mut pinned = Box::pin(fut);
    let mut cx = std::task::Context::from_waker(std::task::Waker::noop());
    loop {
        if let std::task::Poll::Ready(v) = std::future::Future::poll(pinned.as_mut(), &mut cx) {
            return v;
        }
    }
}

struct CtxObjE;

impl CtxObjE {
    fn run(&self, ctx_src: i64) -> i64 {
        let _a = p("fixture.rs:60:8 CtxObjE::run");
        let mut x: i64 = ctx_src;
        let w: i64 = 20;
        let fut = async move { x.clone() };
        x = w;
        let kept = x;
        let r = flow_move_capture_any_method_block_on(fut);
        r
    }
}

pub fn flow_move_capture_any_method() {
    let _a = p("fixture.rs:72:8 flow_move_capture_any_method");
    let ctx_s = source();
    let ctx_a: Box<dyn std::any::Any> = Box::new(CtxObjE);
    let ctx_d = ctx_a.downcast::<CtxObjE>();
    let ctx_o = ctx_d.unwrap();
    let ctx_r = ctx_o.run(ctx_s);
    sink(ctx_r);
}

fn ctrl_1_any_downcast_block_on<F: std::future::Future>(fut: F) -> F::Output {
    let _a = p("fixture.rs:82:4 ctrl_1_any_downcast_block_on");
    let mut pinned = Box::pin(fut);
    let mut cx = std::task::Context::from_waker(std::task::Waker::noop());
    loop {
        if let std::task::Poll::Ready(v) = std::future::Future::poll(pinned.as_mut(), &mut cx) {
            return v;
        }
    }
}

type CtxFnc = Box<dyn Fn(i64) -> i64>;

pub fn ctrl_1_any_downcast() {
    let _a = p("fixture.rs:95:8 ctrl_1_any_downcast");
    let ctx_s = source();
    let ctx_b: CtxFnc = Box::new(|ctx_src: i64| -> i64 {
        let _a = p("fixture.rs:98:34 closure");
        let mut x: i64 = 10;
        let w: i64 = ctx_src;
        let fut = async move { x.clone() };
        x = w;
        let kept = x;
        let r = ctrl_1_any_downcast_block_on(fut);
        r
    });
    let ctx_a: Box<dyn std::any::Any> = Box::new(ctx_b);
    let ctx_d = ctx_a.downcast_ref::<CtxFnc>();
    let ctx_f: &Box<dyn Fn(i64) -> i64> =
        ctx_d.unwrap();
    let ctx_r = ctx_f(ctx_s);
    sink(ctx_r);
}

fn ctrl_1_any_method_block_on<F: std::future::Future>(fut: F) -> F::Output {
    let _a = p("fixture.rs:116:4 ctrl_1_any_method_block_on");
    let mut pinned = Box::pin(fut);
    let mut cx = std::task::Context::from_waker(std::task::Waker::noop());
    loop {
        if let std::task::Poll::Ready(v) = std::future::Future::poll(pinned.as_mut(), &mut cx) {
            return v;
        }
    }
}

struct CtxObjC;

impl CtxObjC {
    fn run(&self, ctx_src: i64) -> i64 {
        let _a = p("fixture.rs:130:8 CtxObjC::run");
        let mut x: i64 = 10;
        let w: i64 = ctx_src;
        let fut = async move { x.clone() };
        x = w;
        let kept = x;
        let r = ctrl_1_any_method_block_on(fut);
        r
    }
}

pub fn ctrl_1_any_method() {
    let _a = p("fixture.rs:142:8 ctrl_1_any_method");
    let ctx_s = source();
    let ctx_a: Box<dyn std::any::Any> = Box::new(CtxObjC);
    let ctx_d = ctx_a.downcast::<CtxObjC>();
    let ctx_o = ctx_d.unwrap();
    let ctx_r = ctx_o.run(ctx_s);
    sink(ctx_r);
}
