#![allow(dead_code, unused_imports, unused_variables)]

pub use rivus_bench_rt::rt; // a body that says `crate::rt::..` finds it here, as in the fixture's crate
use rivus_bench_rt::rt::{p, d, sink, sink_string};

async fn flow_await_output_xmod_leaf(n: i64) -> i64 {
    let _a = p("lib/src/lib.rs:6:10 flow_await_output_xmod_leaf");
    n
}

// Pending once (flow_await_output_xmod_Yield, from the template), so the value b is held in the future's state across the await point.
async fn flow_await_output_xmod_held(n: i64) -> i64 {
    let _a = p("lib/src/lib.rs:12:10 flow_await_output_xmod_held");
    let _y = flow_await_output_xmod_Yield { ready: false }.await;
    n
}

fn flow_await_output_xmod_block_on<F: std::future::Future>(fut: F) -> F::Output {
    let _a = p("lib/src/lib.rs:18:4 flow_await_output_xmod_block_on");
    let mut pinned = Box::pin(fut);
    let mut cx = std::task::Context::from_waker(std::task::Waker::noop());
    loop {
        if let std::task::Poll::Ready(v) = std::future::Future::poll(pinned.as_mut(), &mut cx) {
            return v;
        }
    }
}

#[allow(non_camel_case_types)]
struct flow_await_output_xmod_Yield {
    ready: bool,
}

impl std::future::Future for flow_await_output_xmod_Yield {
    type Output = i32;
    fn poll(mut self: std::pin::Pin<&mut Self>, _cx: &mut std::task::Context<'_>) -> std::task::Poll<i32> {
        let _a = p("lib/src/lib.rs:36:8 flow_await_output_xmod_Yield_poll");
        if self.ready {
            return std::task::Poll::Ready(7);
        }
        self.ready = true;
        std::task::Poll::Pending
    }
}

pub fn ctx_xmod_e(ctx_src: i64) {
    let _a = p("lib/src/lib.rs:46:8 ctx_xmod_e");
    let a: i64 = ctx_src;
    let b: i64 = 20;
    let u: i64 = 30;
    let unused = flow_await_output_xmod_leaf(u);
    let fut = async move {
        let one = flow_await_output_xmod_leaf(a).await;
        let two = flow_await_output_xmod_held(b).await;
        if crate::rt::d() { one } else { two }
    };
    let r = flow_await_output_xmod_block_on(fut);
    sink(r);
}

async fn ctrl_1_xmod_leaf(n: i64) -> i64 {
    let _a = p("lib/src/lib.rs:61:10 ctrl_1_xmod_leaf");
    n
}

// Pending once (ctrl_1_xmod_Yield, from the template), so the value b is held in the future's state across the await point.
async fn ctrl_1_xmod_held(n: i64) -> i64 {
    let _a = p("lib/src/lib.rs:67:10 ctrl_1_xmod_held");
    let _y = ctrl_1_xmod_Yield { ready: false }.await;
    n
}

fn ctrl_1_xmod_block_on<F: std::future::Future>(fut: F) -> F::Output {
    let _a = p("lib/src/lib.rs:73:4 ctrl_1_xmod_block_on");
    let mut pinned = Box::pin(fut);
    let mut cx = std::task::Context::from_waker(std::task::Waker::noop());
    loop {
        if let std::task::Poll::Ready(v) = std::future::Future::poll(pinned.as_mut(), &mut cx) {
            return v;
        }
    }
}

#[allow(non_camel_case_types)]
struct ctrl_1_xmod_Yield {
    ready: bool,
}

impl std::future::Future for ctrl_1_xmod_Yield {
    type Output = i32;
    fn poll(mut self: std::pin::Pin<&mut Self>, _cx: &mut std::task::Context<'_>) -> std::task::Poll<i32> {
        let _a = p("lib/src/lib.rs:91:8 ctrl_1_xmod_Yield_poll");
        if self.ready {
            return std::task::Poll::Ready(7);
        }
        self.ready = true;
        std::task::Poll::Pending
    }
}

pub fn ctx_xmod_c(ctx_src: i64) {
    let _a = p("lib/src/lib.rs:101:8 ctx_xmod_c");
    let a: i64 = 10;
    let b: i64 = 20;
    let u: i64 = ctx_src;
    let unused = ctrl_1_xmod_leaf(u);
    let fut = async move {
        let one = ctrl_1_xmod_leaf(a).await;
        let two = ctrl_1_xmod_held(b).await;
        if crate::rt::d() { one } else { two }
    };
    let r = ctrl_1_xmod_block_on(fut);
    sink(r);
}

async fn flow_await_output_string_xmod_leaf(n: String) -> String {
    let _a = p("lib/src/lib.rs:116:10 flow_await_output_string_xmod_leaf");
    n
}

// Pending once (flow_await_output_string_xmod_Yield, from the template), so the value b is held in the future's state across the await point.
async fn flow_await_output_string_xmod_held(n: String) -> String {
    let _a = p("lib/src/lib.rs:122:10 flow_await_output_string_xmod_held");
    let _y = flow_await_output_string_xmod_Yield { ready: false }.await;
    n
}

fn flow_await_output_string_xmod_block_on<F: std::future::Future>(fut: F) -> F::Output {
    let _a = p("lib/src/lib.rs:128:4 flow_await_output_string_xmod_block_on");
    let mut pinned = Box::pin(fut);
    let mut cx = std::task::Context::from_waker(std::task::Waker::noop());
    loop {
        if let std::task::Poll::Ready(v) = std::future::Future::poll(pinned.as_mut(), &mut cx) {
            return v;
        }
    }
}

#[allow(non_camel_case_types)]
struct flow_await_output_string_xmod_Yield {
    ready: bool,
}

impl std::future::Future for flow_await_output_string_xmod_Yield {
    type Output = i32;
    fn poll(mut self: std::pin::Pin<&mut Self>, _cx: &mut std::task::Context<'_>) -> std::task::Poll<i32> {
        let _a = p("lib/src/lib.rs:146:8 flow_await_output_string_xmod_Yield_poll");
        if self.ready {
            return std::task::Poll::Ready(7);
        }
        self.ready = true;
        std::task::Poll::Pending
    }
}

pub fn ctx_xmod_se(ctx_src: String) {
    let _a = p("lib/src/lib.rs:156:8 ctx_xmod_se");
    let a: String = ctx_src;
    let b: String = "c20".to_string();
    let u: String = "c30".to_string();
    let unused = flow_await_output_string_xmod_leaf(u);
    let fut = async move {
        let one = flow_await_output_string_xmod_leaf(a).await;
        let two = flow_await_output_string_xmod_held(b).await;
        if crate::rt::d() { one } else { two }
    };
    let r = flow_await_output_string_xmod_block_on(fut);
    sink_string(r);
}

async fn ctrl_2_xmod_leaf(n: String) -> String {
    let _a = p("lib/src/lib.rs:171:10 ctrl_2_xmod_leaf");
    n
}

// Pending once (ctrl_2_xmod_Yield, from the template), so the value b is held in the future's state across the await point.
async fn ctrl_2_xmod_held(n: String) -> String {
    let _a = p("lib/src/lib.rs:177:10 ctrl_2_xmod_held");
    let _y = ctrl_2_xmod_Yield { ready: false }.await;
    n
}

fn ctrl_2_xmod_block_on<F: std::future::Future>(fut: F) -> F::Output {
    let _a = p("lib/src/lib.rs:183:4 ctrl_2_xmod_block_on");
    let mut pinned = Box::pin(fut);
    let mut cx = std::task::Context::from_waker(std::task::Waker::noop());
    loop {
        if let std::task::Poll::Ready(v) = std::future::Future::poll(pinned.as_mut(), &mut cx) {
            return v;
        }
    }
}

#[allow(non_camel_case_types)]
struct ctrl_2_xmod_Yield {
    ready: bool,
}

impl std::future::Future for ctrl_2_xmod_Yield {
    type Output = i32;
    fn poll(mut self: std::pin::Pin<&mut Self>, _cx: &mut std::task::Context<'_>) -> std::task::Poll<i32> {
        let _a = p("lib/src/lib.rs:201:8 ctrl_2_xmod_Yield_poll");
        if self.ready {
            return std::task::Poll::Ready(7);
        }
        self.ready = true;
        std::task::Poll::Pending
    }
}

pub fn ctx_xmod_sc(ctx_src: String) {
    let _a = p("lib/src/lib.rs:211:8 ctx_xmod_sc");
    let a: String = "c10".to_string();
    let b: String = "c20".to_string();
    let u: String = ctx_src;
    let unused = ctrl_2_xmod_leaf(u);
    let fut = async move {
        let one = ctrl_2_xmod_leaf(a).await;
        let two = ctrl_2_xmod_held(b).await;
        if crate::rt::d() { one } else { two }
    };
    let r = ctrl_2_xmod_block_on(fut);
    sink_string(r);
}
