use crate::rt::{p, t};

pub fn fixture() {
    let _a = p("fixture.rs:3:8 fixture");
    t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{d, sink, sink_string, source, source_string};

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

type CtxFne = Box<dyn Fn(i64)>;

pub fn flow_await_output_any_downcast() {
    let _a = p("fixture.rs:54:8 flow_await_output_any_downcast");
    let ctx_s = source();
    let ctx_b: CtxFne = Box::new(|ctx_src: i64| {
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
        sink(r);
    });
    let ctx_a: Box<dyn std::any::Any> = Box::new(ctx_b);
    let ctx_d = ctx_a.downcast_ref::<CtxFne>();
    let ctx_f: &Box<dyn Fn(i64)> =
        ctx_d.unwrap();
    ctx_f(ctx_s);
}

async fn ctrl_1_any_downcast_leaf(n: i64) -> i64 {
    let _a = p("fixture.rs:78:10 ctrl_1_any_downcast_leaf");
    n
}

// Pending once (ctrl_1_any_downcast_Yield, from the template), so the value b is held in the future's state across the await point.
async fn ctrl_1_any_downcast_held(n: i64) -> i64 {
    let _a = p("fixture.rs:84:10 ctrl_1_any_downcast_held");
    let _y = ctrl_1_any_downcast_Yield { ready: false }.await;
    n
}

fn ctrl_1_any_downcast_block_on<F: std::future::Future>(fut: F) -> F::Output {
    let _a = p("fixture.rs:90:4 ctrl_1_any_downcast_block_on");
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
        let _a = p("fixture.rs:108:8 ctrl_1_any_downcast_Yield_poll");
        if self.ready {
            return std::task::Poll::Ready(7);
        }
        self.ready = true;
        std::task::Poll::Pending
    }
}

type CtxFnc = Box<dyn Fn(i64)>;

pub fn ctrl_1_any_downcast() {
    let _a = p("fixture.rs:120:8 ctrl_1_any_downcast");
    let ctx_s = source();
    let ctx_b: CtxFnc = Box::new(|ctx_src: i64| {
        let _a = p("fixture.rs:123:34 closure");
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
        sink(r);
    });
    let ctx_a: Box<dyn std::any::Any> = Box::new(ctx_b);
    let ctx_d = ctx_a.downcast_ref::<CtxFnc>();
    let ctx_f: &Box<dyn Fn(i64)> =
        ctx_d.unwrap();
    ctx_f(ctx_s);
}

async fn flow_await_output_string_any_downcast_leaf(n: String) -> String {
    let _a = p("fixture.rs:144:10 flow_await_output_string_any_downcast_leaf");
    n
}

// Pending once (flow_await_output_string_any_downcast_Yield, from the template), so the value b is held in the future's state across the await point.
async fn flow_await_output_string_any_downcast_held(n: String) -> String {
    let _a = p("fixture.rs:150:10 flow_await_output_string_any_downcast_held");
    let _y = flow_await_output_string_any_downcast_Yield { ready: false }.await;
    n
}

fn flow_await_output_string_any_downcast_block_on<F: std::future::Future>(fut: F) -> F::Output {
    let _a = p("fixture.rs:156:4 flow_await_output_string_any_downcast_block_on");
    let mut pinned = Box::pin(fut);
    let mut cx = std::task::Context::from_waker(std::task::Waker::noop());
    loop {
        if let std::task::Poll::Ready(v) = std::future::Future::poll(pinned.as_mut(), &mut cx) {
            return v;
        }
    }
}

#[allow(non_camel_case_types)]
struct flow_await_output_string_any_downcast_Yield {
    ready: bool,
}

impl std::future::Future for flow_await_output_string_any_downcast_Yield {
    type Output = i32;
    fn poll(mut self: std::pin::Pin<&mut Self>, _cx: &mut std::task::Context<'_>) -> std::task::Poll<i32> {
        let _a = p("fixture.rs:174:8 flow_await_output_string_any_downcast_Yield_poll");
        if self.ready {
            return std::task::Poll::Ready(7);
        }
        self.ready = true;
        std::task::Poll::Pending
    }
}

type CtxFnse = Box<dyn Fn(String)>;

pub fn flow_await_output_string_any_downcast() {
    let _a = p("fixture.rs:186:8 flow_await_output_string_any_downcast");
    let ctx_s = source_string();
    let ctx_b: CtxFnse = Box::new(|ctx_src: String| {
        let _a = p("fixture.rs:189:35 closure");
        let a: String = ctx_src;
        let b: String = "c20".to_string();
        let u: String = "c30".to_string();
        let unused = flow_await_output_string_any_downcast_leaf(u);
        let fut = async move {
            let one = flow_await_output_string_any_downcast_leaf(a).await;
            let two = flow_await_output_string_any_downcast_held(b).await;
            if crate::rt::d() { one } else { two }
        };
        let r = flow_await_output_string_any_downcast_block_on(fut);
        sink_string(r);
    });
    let ctx_a: Box<dyn std::any::Any> = Box::new(ctx_b);
    let ctx_d = ctx_a.downcast_ref::<CtxFnse>();
    let ctx_f: &Box<dyn Fn(String)> =
        ctx_d.unwrap();
    ctx_f(ctx_s);
}

async fn ctrl_2_any_downcast_leaf(n: String) -> String {
    let _a = p("fixture.rs:210:10 ctrl_2_any_downcast_leaf");
    n
}

// Pending once (ctrl_2_any_downcast_Yield, from the template), so the value b is held in the future's state across the await point.
async fn ctrl_2_any_downcast_held(n: String) -> String {
    let _a = p("fixture.rs:216:10 ctrl_2_any_downcast_held");
    let _y = ctrl_2_any_downcast_Yield { ready: false }.await;
    n
}

fn ctrl_2_any_downcast_block_on<F: std::future::Future>(fut: F) -> F::Output {
    let _a = p("fixture.rs:222:4 ctrl_2_any_downcast_block_on");
    let mut pinned = Box::pin(fut);
    let mut cx = std::task::Context::from_waker(std::task::Waker::noop());
    loop {
        if let std::task::Poll::Ready(v) = std::future::Future::poll(pinned.as_mut(), &mut cx) {
            return v;
        }
    }
}

#[allow(non_camel_case_types)]
struct ctrl_2_any_downcast_Yield {
    ready: bool,
}

impl std::future::Future for ctrl_2_any_downcast_Yield {
    type Output = i32;
    fn poll(mut self: std::pin::Pin<&mut Self>, _cx: &mut std::task::Context<'_>) -> std::task::Poll<i32> {
        let _a = p("fixture.rs:240:8 ctrl_2_any_downcast_Yield_poll");
        if self.ready {
            return std::task::Poll::Ready(7);
        }
        self.ready = true;
        std::task::Poll::Pending
    }
}

type CtxFnsc = Box<dyn Fn(String)>;

pub fn ctrl_2_any_downcast() {
    let _a = p("fixture.rs:252:8 ctrl_2_any_downcast");
    let ctx_s = source_string();
    let ctx_b: CtxFnsc = Box::new(|ctx_src: String| {
        let _a = p("fixture.rs:255:35 closure");
        let a: String = "c10".to_string();
        let b: String = "c20".to_string();
        let u: String = ctx_src;
        let unused = ctrl_2_any_downcast_leaf(u);
        let fut = async move {
            let one = ctrl_2_any_downcast_leaf(a).await;
            let two = ctrl_2_any_downcast_held(b).await;
            if crate::rt::d() { one } else { two }
        };
        let r = ctrl_2_any_downcast_block_on(fut);
        sink_string(r);
    });
    let ctx_a: Box<dyn std::any::Any> = Box::new(ctx_b);
    let ctx_d = ctx_a.downcast_ref::<CtxFnsc>();
    let ctx_f: &Box<dyn Fn(String)> =
        ctx_d.unwrap();
    ctx_f(ctx_s);
}
