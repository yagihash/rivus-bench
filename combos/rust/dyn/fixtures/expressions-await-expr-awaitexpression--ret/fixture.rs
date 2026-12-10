use crate::rt::{p, t};

pub fn fixture() {
    let _a = p("fixture.rs:3:8 fixture");
    t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{d, sink, source};

async fn flow_await_output_any_downcast_leaf(n: i64) -> i64 {
    let _a = p("fixture.rs:12:10 flow_await_output_any_downcast_leaf");
    n
}

// Pending once (flow_await_output_any_downcast_Yield, from the template), so the value b is held in the future's state across the await point.
async fn flow_await_output_any_downcast_held(n: i64) -> i64 {
    let _a = p("fixture.rs:18:10 flow_await_output_any_downcast_held");
    let _y = flow_await_output_any_downcast_Yield { ready: false }.await;
    n
}

fn flow_await_output_any_downcast_block_on<F: std::future::Future>(fut: F) -> F::Output {
    let _a = p("fixture.rs:24:4 flow_await_output_any_downcast_block_on");
    let mut pinned = Box::pin(fut);
    let mut cx = std::task::Context::from_waker(std::task::Waker::noop());
    loop {
        if let std::task::Poll::Ready(v) = std::future::Future::poll(pinned.as_mut(), &mut cx) {
            return v;
        }
    }
}

#[allow(non_camel_case_types)]
struct flow_await_output_any_downcast_Yield {
    ready: bool,
}

impl std::future::Future for flow_await_output_any_downcast_Yield {
    type Output = i32;
    fn poll(mut self: std::pin::Pin<&mut Self>, _cx: &mut std::task::Context<'_>) -> std::task::Poll<i32> {
        let _a = p("fixture.rs:42:8 flow_await_output_any_downcast_Yield_poll");
        if self.ready {
            return std::task::Poll::Ready(7);
        }
        self.ready = true;
        std::task::Poll::Pending
    }
}

type CtxFne = Box<dyn Fn(i64) -> i64>;

pub fn flow_await_output_any_downcast() {
    let _a = p("fixture.rs:54:8 flow_await_output_any_downcast");
    let ctx_s = source();
    let ctx_b: CtxFne = Box::new(|ctx_src: i64| -> i64 {
        let _a = p("fixture.rs:57:34 closure");
        let a: i64 = ctx_src;
        let b: i64 = 20;
        let u: i64 = 30;
        let unused = flow_await_output_any_downcast_leaf(u);
        let fut = async move {
            let one = flow_await_output_any_downcast_leaf(a).await;
            let two = flow_await_output_any_downcast_held(b).await;
            if crate::rt::d() { one } else { two }
        };
        let r = flow_await_output_any_downcast_block_on(fut);
        r
    });
    let ctx_a: Box<dyn std::any::Any> = Box::new(ctx_b);
    let ctx_d = ctx_a.downcast_ref::<CtxFne>();
    let ctx_f: &Box<dyn Fn(i64) -> i64> =
        ctx_d.unwrap();
    let ctx_r = ctx_f(ctx_s);
    sink(ctx_r);
}

async fn flow_await_output_any_method_leaf(n: i64) -> i64 {
    let _a = p("fixture.rs:79:10 flow_await_output_any_method_leaf");
    n
}

// Pending once (flow_await_output_any_method_Yield, from the template), so the value b is held in the future's state across the await point.
async fn flow_await_output_any_method_held(n: i64) -> i64 {
    let _a = p("fixture.rs:85:10 flow_await_output_any_method_held");
    let _y = flow_await_output_any_method_Yield { ready: false }.await;
    n
}

fn flow_await_output_any_method_block_on<F: std::future::Future>(fut: F) -> F::Output {
    let _a = p("fixture.rs:91:4 flow_await_output_any_method_block_on");
    let mut pinned = Box::pin(fut);
    let mut cx = std::task::Context::from_waker(std::task::Waker::noop());
    loop {
        if let std::task::Poll::Ready(v) = std::future::Future::poll(pinned.as_mut(), &mut cx) {
            return v;
        }
    }
}

#[allow(non_camel_case_types)]
struct flow_await_output_any_method_Yield {
    ready: bool,
}

impl std::future::Future for flow_await_output_any_method_Yield {
    type Output = i32;
    fn poll(mut self: std::pin::Pin<&mut Self>, _cx: &mut std::task::Context<'_>) -> std::task::Poll<i32> {
        let _a = p("fixture.rs:109:8 flow_await_output_any_method_Yield_poll");
        if self.ready {
            return std::task::Poll::Ready(7);
        }
        self.ready = true;
        std::task::Poll::Pending
    }
}

struct CtxObjE;

impl CtxObjE {
    fn run(&self, ctx_src: i64) -> i64 {
        let _a = p("fixture.rs:122:8 CtxObjE::run");
        let a: i64 = ctx_src;
        let b: i64 = 20;
        let u: i64 = 30;
        let unused = flow_await_output_any_method_leaf(u);
        let fut = async move {
            let one = flow_await_output_any_method_leaf(a).await;
            let two = flow_await_output_any_method_held(b).await;
            if crate::rt::d() { one } else { two }
        };
        let r = flow_await_output_any_method_block_on(fut);
        r
    }
}

pub fn flow_await_output_any_method() {
    let _a = p("fixture.rs:138:8 flow_await_output_any_method");
    let ctx_s = source();
    let ctx_a: Box<dyn std::any::Any> = Box::new(CtxObjE);
    let ctx_d = ctx_a.downcast::<CtxObjE>();
    let ctx_o = ctx_d.unwrap();
    let ctx_r = ctx_o.run(ctx_s);
    sink(ctx_r);
}

async fn ctrl_1_any_downcast_leaf(n: i64) -> i64 {
    let _a = p("fixture.rs:148:10 ctrl_1_any_downcast_leaf");
    n
}

// Pending once (ctrl_1_any_downcast_Yield, from the template), so the value b is held in the future's state across the await point.
async fn ctrl_1_any_downcast_held(n: i64) -> i64 {
    let _a = p("fixture.rs:154:10 ctrl_1_any_downcast_held");
    let _y = ctrl_1_any_downcast_Yield { ready: false }.await;
    n
}

fn ctrl_1_any_downcast_block_on<F: std::future::Future>(fut: F) -> F::Output {
    let _a = p("fixture.rs:160:4 ctrl_1_any_downcast_block_on");
    let mut pinned = Box::pin(fut);
    let mut cx = std::task::Context::from_waker(std::task::Waker::noop());
    loop {
        if let std::task::Poll::Ready(v) = std::future::Future::poll(pinned.as_mut(), &mut cx) {
            return v;
        }
    }
}

#[allow(non_camel_case_types)]
struct ctrl_1_any_downcast_Yield {
    ready: bool,
}

impl std::future::Future for ctrl_1_any_downcast_Yield {
    type Output = i32;
    fn poll(mut self: std::pin::Pin<&mut Self>, _cx: &mut std::task::Context<'_>) -> std::task::Poll<i32> {
        let _a = p("fixture.rs:178:8 ctrl_1_any_downcast_Yield_poll");
        if self.ready {
            return std::task::Poll::Ready(7);
        }
        self.ready = true;
        std::task::Poll::Pending
    }
}

type CtxFnc = Box<dyn Fn(i64) -> i64>;

pub fn ctrl_1_any_downcast() {
    let _a = p("fixture.rs:190:8 ctrl_1_any_downcast");
    let ctx_s = source();
    let ctx_b: CtxFnc = Box::new(|ctx_src: i64| -> i64 {
        let _a = p("fixture.rs:193:34 closure");
        let a: i64 = 10;
        let b: i64 = 20;
        let u: i64 = ctx_src;
        let unused = ctrl_1_any_downcast_leaf(u);
        let fut = async move {
            let one = ctrl_1_any_downcast_leaf(a).await;
            let two = ctrl_1_any_downcast_held(b).await;
            if crate::rt::d() { one } else { two }
        };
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

async fn ctrl_1_any_method_leaf(n: i64) -> i64 {
    let _a = p("fixture.rs:215:10 ctrl_1_any_method_leaf");
    n
}

// Pending once (ctrl_1_any_method_Yield, from the template), so the value b is held in the future's state across the await point.
async fn ctrl_1_any_method_held(n: i64) -> i64 {
    let _a = p("fixture.rs:221:10 ctrl_1_any_method_held");
    let _y = ctrl_1_any_method_Yield { ready: false }.await;
    n
}

fn ctrl_1_any_method_block_on<F: std::future::Future>(fut: F) -> F::Output {
    let _a = p("fixture.rs:227:4 ctrl_1_any_method_block_on");
    let mut pinned = Box::pin(fut);
    let mut cx = std::task::Context::from_waker(std::task::Waker::noop());
    loop {
        if let std::task::Poll::Ready(v) = std::future::Future::poll(pinned.as_mut(), &mut cx) {
            return v;
        }
    }
}

#[allow(non_camel_case_types)]
struct ctrl_1_any_method_Yield {
    ready: bool,
}

impl std::future::Future for ctrl_1_any_method_Yield {
    type Output = i32;
    fn poll(mut self: std::pin::Pin<&mut Self>, _cx: &mut std::task::Context<'_>) -> std::task::Poll<i32> {
        let _a = p("fixture.rs:245:8 ctrl_1_any_method_Yield_poll");
        if self.ready {
            return std::task::Poll::Ready(7);
        }
        self.ready = true;
        std::task::Poll::Pending
    }
}

struct CtxObjC;

impl CtxObjC {
    fn run(&self, ctx_src: i64) -> i64 {
        let _a = p("fixture.rs:258:8 CtxObjC::run");
        let a: i64 = 10;
        let b: i64 = 20;
        let u: i64 = ctx_src;
        let unused = ctrl_1_any_method_leaf(u);
        let fut = async move {
            let one = ctrl_1_any_method_leaf(a).await;
            let two = ctrl_1_any_method_held(b).await;
            if crate::rt::d() { one } else { two }
        };
        let r = ctrl_1_any_method_block_on(fut);
        r
    }
}

pub fn ctrl_1_any_method() {
    let _a = p("fixture.rs:274:8 ctrl_1_any_method");
    let ctx_s = source();
    let ctx_a: Box<dyn std::any::Any> = Box::new(CtxObjC);
    let ctx_d = ctx_a.downcast::<CtxObjC>();
    let ctx_o = ctx_d.unwrap();
    let ctx_r = ctx_o.run(ctx_s);
    sink(ctx_r);
}
