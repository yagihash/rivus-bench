use crate::rt::{p, t};

pub fn fixture() {
    let _a = p("fixture.rs:3:8 fixture");
    t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{sink, sink_string, source, source_string};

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

type CtxFne = Box<dyn Fn(i64)>;

pub fn flow_move_capture_any_downcast() {
    let _a = p("fixture.rs:25:8 flow_move_capture_any_downcast");
    let ctx_s = source();
    let ctx_b: CtxFne = Box::new(|ctx_src: i64| {
        let _a = p("fixture.rs:28:34 closure");
        let mut x: i64 = ctx_src;
        let w: i64 = 20;
        let fut = async move { x.clone() };
        x = w;
        let kept = x;
        let r = flow_move_capture_any_downcast_block_on(fut);
        sink(r);
    });
    let ctx_a: Box<dyn std::any::Any> = Box::new(ctx_b);
    let ctx_d = ctx_a.downcast_ref::<CtxFne>();
    let ctx_f: &Box<dyn Fn(i64)> =
        ctx_d.unwrap();
    ctx_f(ctx_s);
}

fn flow_move_capture_any_method_block_on<F: std::future::Future>(fut: F) -> F::Output {
    let _a = p("fixture.rs:45:4 flow_move_capture_any_method_block_on");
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
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:59:8 CtxObjE::run");
        let mut x: i64 = ctx_src;
        let w: i64 = 20;
        let fut = async move { x.clone() };
        x = w;
        let kept = x;
        let r = flow_move_capture_any_method_block_on(fut);
        sink(r);
    }
}

pub fn flow_move_capture_any_method() {
    let _a = p("fixture.rs:71:8 flow_move_capture_any_method");
    let ctx_s = source();
    let ctx_a: Box<dyn std::any::Any> = Box::new(CtxObjE);
    let ctx_d = ctx_a.downcast::<CtxObjE>();
    let ctx_o = ctx_d.unwrap();
    ctx_o.run(ctx_s);
}

fn ctrl_1_any_downcast_block_on<F: std::future::Future>(fut: F) -> F::Output {
    let _a = p("fixture.rs:80:4 ctrl_1_any_downcast_block_on");
    let mut pinned = Box::pin(fut);
    let mut cx = std::task::Context::from_waker(std::task::Waker::noop());
    loop {
        if let std::task::Poll::Ready(v) = std::future::Future::poll(pinned.as_mut(), &mut cx) {
            return v;
        }
    }
}

type CtxFnc = Box<dyn Fn(i64)>;

pub fn ctrl_1_any_downcast() {
    let _a = p("fixture.rs:93:8 ctrl_1_any_downcast");
    let ctx_s = source();
    let ctx_b: CtxFnc = Box::new(|ctx_src: i64| {
        let _a = p("fixture.rs:96:34 closure");
        let mut x: i64 = 10;
        let w: i64 = ctx_src;
        let fut = async move { x.clone() };
        x = w;
        let kept = x;
        let r = ctrl_1_any_downcast_block_on(fut);
        sink(r);
    });
    let ctx_a: Box<dyn std::any::Any> = Box::new(ctx_b);
    let ctx_d = ctx_a.downcast_ref::<CtxFnc>();
    let ctx_f: &Box<dyn Fn(i64)> =
        ctx_d.unwrap();
    ctx_f(ctx_s);
}

fn ctrl_1_any_method_block_on<F: std::future::Future>(fut: F) -> F::Output {
    let _a = p("fixture.rs:113:4 ctrl_1_any_method_block_on");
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
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:127:8 CtxObjC::run");
        let mut x: i64 = 10;
        let w: i64 = ctx_src;
        let fut = async move { x.clone() };
        x = w;
        let kept = x;
        let r = ctrl_1_any_method_block_on(fut);
        sink(r);
    }
}

pub fn ctrl_1_any_method() {
    let _a = p("fixture.rs:139:8 ctrl_1_any_method");
    let ctx_s = source();
    let ctx_a: Box<dyn std::any::Any> = Box::new(CtxObjC);
    let ctx_d = ctx_a.downcast::<CtxObjC>();
    let ctx_o = ctx_d.unwrap();
    ctx_o.run(ctx_s);
}

fn flow_move_capture_string_any_downcast_block_on<F: std::future::Future>(fut: F) -> F::Output {
    let _a = p("fixture.rs:148:4 flow_move_capture_string_any_downcast_block_on");
    let mut pinned = Box::pin(fut);
    let mut cx = std::task::Context::from_waker(std::task::Waker::noop());
    loop {
        if let std::task::Poll::Ready(v) = std::future::Future::poll(pinned.as_mut(), &mut cx) {
            return v;
        }
    }
}

type CtxFnse = Box<dyn Fn(String)>;

pub fn flow_move_capture_string_any_downcast() {
    let _a = p("fixture.rs:161:8 flow_move_capture_string_any_downcast");
    let ctx_s = source_string();
    let ctx_b: CtxFnse = Box::new(|ctx_src: String| {
        let _a = p("fixture.rs:164:35 closure");
        let mut x: String = ctx_src;
        let w: String = "c20".to_string();
        let fut = async move { x.clone() };
        x = w;
        let kept = x;
        let r = flow_move_capture_string_any_downcast_block_on(fut);
        sink_string(r);
    });
    let ctx_a: Box<dyn std::any::Any> = Box::new(ctx_b);
    let ctx_d = ctx_a.downcast_ref::<CtxFnse>();
    let ctx_f: &Box<dyn Fn(String)> =
        ctx_d.unwrap();
    ctx_f(ctx_s);
}

fn flow_move_capture_string_any_method_block_on<F: std::future::Future>(fut: F) -> F::Output {
    let _a = p("fixture.rs:181:4 flow_move_capture_string_any_method_block_on");
    let mut pinned = Box::pin(fut);
    let mut cx = std::task::Context::from_waker(std::task::Waker::noop());
    loop {
        if let std::task::Poll::Ready(v) = std::future::Future::poll(pinned.as_mut(), &mut cx) {
            return v;
        }
    }
}

struct CtxObjSE;

impl CtxObjSE {
    fn run(&self, ctx_src: String) {
        let _a = p("fixture.rs:195:8 CtxObjSE::run");
        let mut x: String = ctx_src;
        let w: String = "c20".to_string();
        let fut = async move { x.clone() };
        x = w;
        let kept = x;
        let r = flow_move_capture_string_any_method_block_on(fut);
        sink_string(r);
    }
}

pub fn flow_move_capture_string_any_method() {
    let _a = p("fixture.rs:207:8 flow_move_capture_string_any_method");
    let ctx_s = source_string();
    let ctx_a: Box<dyn std::any::Any> = Box::new(CtxObjSE);
    let ctx_d = ctx_a.downcast::<CtxObjSE>();
    let ctx_o = ctx_d.unwrap();
    ctx_o.run(ctx_s);
}

fn ctrl_2_any_downcast_block_on<F: std::future::Future>(fut: F) -> F::Output {
    let _a = p("fixture.rs:216:4 ctrl_2_any_downcast_block_on");
    let mut pinned = Box::pin(fut);
    let mut cx = std::task::Context::from_waker(std::task::Waker::noop());
    loop {
        if let std::task::Poll::Ready(v) = std::future::Future::poll(pinned.as_mut(), &mut cx) {
            return v;
        }
    }
}

type CtxFnsc = Box<dyn Fn(String)>;

pub fn ctrl_2_any_downcast() {
    let _a = p("fixture.rs:229:8 ctrl_2_any_downcast");
    let ctx_s = source_string();
    let ctx_b: CtxFnsc = Box::new(|ctx_src: String| {
        let _a = p("fixture.rs:232:35 closure");
        let mut x: String = "c10".to_string();
        let w: String = ctx_src;
        let fut = async move { x.clone() };
        x = w;
        let kept = x;
        let r = ctrl_2_any_downcast_block_on(fut);
        sink_string(r);
    });
    let ctx_a: Box<dyn std::any::Any> = Box::new(ctx_b);
    let ctx_d = ctx_a.downcast_ref::<CtxFnsc>();
    let ctx_f: &Box<dyn Fn(String)> =
        ctx_d.unwrap();
    ctx_f(ctx_s);
}

fn ctrl_2_any_method_block_on<F: std::future::Future>(fut: F) -> F::Output {
    let _a = p("fixture.rs:249:4 ctrl_2_any_method_block_on");
    let mut pinned = Box::pin(fut);
    let mut cx = std::task::Context::from_waker(std::task::Waker::noop());
    loop {
        if let std::task::Poll::Ready(v) = std::future::Future::poll(pinned.as_mut(), &mut cx) {
            return v;
        }
    }
}

struct CtxObjSC;

impl CtxObjSC {
    fn run(&self, ctx_src: String) {
        let _a = p("fixture.rs:263:8 CtxObjSC::run");
        let mut x: String = "c10".to_string();
        let w: String = ctx_src;
        let fut = async move { x.clone() };
        x = w;
        let kept = x;
        let r = ctrl_2_any_method_block_on(fut);
        sink_string(r);
    }
}

pub fn ctrl_2_any_method() {
    let _a = p("fixture.rs:275:8 ctrl_2_any_method");
    let ctx_s = source_string();
    let ctx_a: Box<dyn std::any::Any> = Box::new(CtxObjSC);
    let ctx_d = ctx_a.downcast::<CtxObjSC>();
    let ctx_o = ctx_d.unwrap();
    ctx_o.run(ctx_s);
}
