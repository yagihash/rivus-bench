use crate::rt::{p, t};

pub fn fixture() {
    let _a = p("fixture.rs:3:8 fixture");
    t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{d, sink, source};

async fn flow_await_output_thread_leaf(n: i64) -> i64 {
    let _a = p("fixture.rs:12:10 flow_await_output_thread_leaf");
    n
}

// Pending once (flow_await_output_thread_Yield, from the template), so the value b is held in the future's state across the await point.
async fn flow_await_output_thread_held(n: i64) -> i64 {
    let _a = p("fixture.rs:18:10 flow_await_output_thread_held");
    let _y = flow_await_output_thread_Yield { ready: false }.await;
    n
}

fn flow_await_output_thread_block_on<F: std::future::Future>(fut: F) -> F::Output {
    let _a = p("fixture.rs:24:4 flow_await_output_thread_block_on");
    let mut pinned = Box::pin(fut);
    let mut cx = std::task::Context::from_waker(std::task::Waker::noop());
    loop {
        if let std::task::Poll::Ready(v) = std::future::Future::poll(pinned.as_mut(), &mut cx) {
            return v;
        }
    }
}

#[allow(non_camel_case_types)]
struct flow_await_output_thread_Yield {
    ready: bool,
}

impl std::future::Future for flow_await_output_thread_Yield {
    type Output = i32;
    fn poll(mut self: std::pin::Pin<&mut Self>, _cx: &mut std::task::Context<'_>) -> std::task::Poll<i32> {
        let _a = p("fixture.rs:42:8 flow_await_output_thread_Yield_poll");
        if self.ready {
            return std::task::Poll::Ready(7);
        }
        self.ready = true;
        std::task::Poll::Pending
    }
}

pub fn ctx_thread_e(ctx_src: i64) -> i64 {
    let _a = p("fixture.rs:52:8 ctx_thread_e");
    let a: i64 = ctx_src;
    let b: i64 = 20;
    let u: i64 = 30;
    let unused = flow_await_output_thread_leaf(u);
    let fut = async move {
        let one = flow_await_output_thread_leaf(a).await;
        let two = flow_await_output_thread_held(b).await;
        if crate::rt::d() { one } else { two }
    };
    let r = flow_await_output_thread_block_on(fut);
    r
}

pub fn flow_await_output_thread() {
    let _a = p("fixture.rs:67:8 flow_await_output_thread");
    let ctx_s = source();
    let ctx_h = std::thread::spawn(move || -> i64 {
        let _a = p("fixture.rs:70:36 closure");
        ctx_thread_e(ctx_s)
    });
    let ctx_j = ctx_h.join();
    let ctx_r = ctx_j.unwrap();
    sink(ctx_r);
}

async fn flow_await_output_mpsc_leaf(n: i64) -> i64 {
    let _a = p("fixture.rs:79:10 flow_await_output_mpsc_leaf");
    n
}

// Pending once (flow_await_output_mpsc_Yield, from the template), so the value b is held in the future's state across the await point.
async fn flow_await_output_mpsc_held(n: i64) -> i64 {
    let _a = p("fixture.rs:85:10 flow_await_output_mpsc_held");
    let _y = flow_await_output_mpsc_Yield { ready: false }.await;
    n
}

fn flow_await_output_mpsc_block_on<F: std::future::Future>(fut: F) -> F::Output {
    let _a = p("fixture.rs:91:4 flow_await_output_mpsc_block_on");
    let mut pinned = Box::pin(fut);
    let mut cx = std::task::Context::from_waker(std::task::Waker::noop());
    loop {
        if let std::task::Poll::Ready(v) = std::future::Future::poll(pinned.as_mut(), &mut cx) {
            return v;
        }
    }
}

#[allow(non_camel_case_types)]
struct flow_await_output_mpsc_Yield {
    ready: bool,
}

impl std::future::Future for flow_await_output_mpsc_Yield {
    type Output = i32;
    fn poll(mut self: std::pin::Pin<&mut Self>, _cx: &mut std::task::Context<'_>) -> std::task::Poll<i32> {
        let _a = p("fixture.rs:109:8 flow_await_output_mpsc_Yield_poll");
        if self.ready {
            return std::task::Poll::Ready(7);
        }
        self.ready = true;
        std::task::Poll::Pending
    }
}

pub fn ctx_mpsc_e(ctx_src: i64) -> i64 {
    let _a = p("fixture.rs:119:8 ctx_mpsc_e");
    let a: i64 = ctx_src;
    let b: i64 = 20;
    let u: i64 = 30;
    let unused = flow_await_output_mpsc_leaf(u);
    let fut = async move {
        let one = flow_await_output_mpsc_leaf(a).await;
        let two = flow_await_output_mpsc_held(b).await;
        if crate::rt::d() { one } else { two }
    };
    let r = flow_await_output_mpsc_block_on(fut);
    r
}

pub fn flow_await_output_mpsc() {
    let _a = p("fixture.rs:134:8 flow_await_output_mpsc");
    let ctx_s = source();
    let ctx_ch = std::sync::mpsc::channel::<i64>();
    let ctx_tx = ctx_ch.0;
    let ctx_rx = ctx_ch.1;
    let ctx_h = std::thread::spawn(move || {
        let _a = p("fixture.rs:140:36 closure");
        let ctx_v = ctx_mpsc_e(ctx_s);
        let ctx_sent = ctx_tx.send(ctx_v);
        ctx_sent.unwrap();
    });
    let ctx_got = ctx_rx.recv();
    let ctx_r = ctx_got.unwrap();
    let ctx_j = ctx_h.join();
    ctx_j.unwrap();
    sink(ctx_r);
}

async fn flow_await_output_scope_leaf(n: i64) -> i64 {
    let _a = p("fixture.rs:153:10 flow_await_output_scope_leaf");
    n
}

// Pending once (flow_await_output_scope_Yield, from the template), so the value b is held in the future's state across the await point.
async fn flow_await_output_scope_held(n: i64) -> i64 {
    let _a = p("fixture.rs:159:10 flow_await_output_scope_held");
    let _y = flow_await_output_scope_Yield { ready: false }.await;
    n
}

fn flow_await_output_scope_block_on<F: std::future::Future>(fut: F) -> F::Output {
    let _a = p("fixture.rs:165:4 flow_await_output_scope_block_on");
    let mut pinned = Box::pin(fut);
    let mut cx = std::task::Context::from_waker(std::task::Waker::noop());
    loop {
        if let std::task::Poll::Ready(v) = std::future::Future::poll(pinned.as_mut(), &mut cx) {
            return v;
        }
    }
}

#[allow(non_camel_case_types)]
struct flow_await_output_scope_Yield {
    ready: bool,
}

impl std::future::Future for flow_await_output_scope_Yield {
    type Output = i32;
    fn poll(mut self: std::pin::Pin<&mut Self>, _cx: &mut std::task::Context<'_>) -> std::task::Poll<i32> {
        let _a = p("fixture.rs:183:8 flow_await_output_scope_Yield_poll");
        if self.ready {
            return std::task::Poll::Ready(7);
        }
        self.ready = true;
        std::task::Poll::Pending
    }
}

pub fn ctx_scope_e(ctx_src: i64) -> i64 {
    let _a = p("fixture.rs:193:8 ctx_scope_e");
    let a: i64 = ctx_src;
    let b: i64 = 20;
    let u: i64 = 30;
    let unused = flow_await_output_scope_leaf(u);
    let fut = async move {
        let one = flow_await_output_scope_leaf(a).await;
        let two = flow_await_output_scope_held(b).await;
        if crate::rt::d() { one } else { two }
    };
    let r = flow_await_output_scope_block_on(fut);
    r
}

pub fn flow_await_output_scope() {
    let _a = p("fixture.rs:208:8 flow_await_output_scope");
    let ctx_s = source();
    let ctx_r = std::thread::scope(|s| -> i64 {
        let _a = p("fixture.rs:211:37 closure");
        let ctx_h = s.spawn(|| -> i64 {
            let _a = p("fixture.rs:213:29 closure");
            ctx_scope_e(ctx_s)
        });
        let ctx_j = ctx_h.join();
        ctx_j.unwrap()
    });
    sink(ctx_r);
}

async fn ctrl_1_thread_leaf(n: i64) -> i64 {
    let _a = p("fixture.rs:223:10 ctrl_1_thread_leaf");
    n
}

// Pending once (ctrl_1_thread_Yield, from the template), so the value b is held in the future's state across the await point.
async fn ctrl_1_thread_held(n: i64) -> i64 {
    let _a = p("fixture.rs:229:10 ctrl_1_thread_held");
    let _y = ctrl_1_thread_Yield { ready: false }.await;
    n
}

fn ctrl_1_thread_block_on<F: std::future::Future>(fut: F) -> F::Output {
    let _a = p("fixture.rs:235:4 ctrl_1_thread_block_on");
    let mut pinned = Box::pin(fut);
    let mut cx = std::task::Context::from_waker(std::task::Waker::noop());
    loop {
        if let std::task::Poll::Ready(v) = std::future::Future::poll(pinned.as_mut(), &mut cx) {
            return v;
        }
    }
}

#[allow(non_camel_case_types)]
struct ctrl_1_thread_Yield {
    ready: bool,
}

impl std::future::Future for ctrl_1_thread_Yield {
    type Output = i32;
    fn poll(mut self: std::pin::Pin<&mut Self>, _cx: &mut std::task::Context<'_>) -> std::task::Poll<i32> {
        let _a = p("fixture.rs:253:8 ctrl_1_thread_Yield_poll");
        if self.ready {
            return std::task::Poll::Ready(7);
        }
        self.ready = true;
        std::task::Poll::Pending
    }
}

pub fn ctx_thread_c(ctx_src: i64) -> i64 {
    let _a = p("fixture.rs:263:8 ctx_thread_c");
    let a: i64 = 10;
    let b: i64 = 20;
    let u: i64 = ctx_src;
    let unused = ctrl_1_thread_leaf(u);
    let fut = async move {
        let one = ctrl_1_thread_leaf(a).await;
        let two = ctrl_1_thread_held(b).await;
        if crate::rt::d() { one } else { two }
    };
    let r = ctrl_1_thread_block_on(fut);
    r
}

pub fn ctrl_1_thread() {
    let _a = p("fixture.rs:278:8 ctrl_1_thread");
    let ctx_s = source();
    let ctx_h = std::thread::spawn(move || -> i64 {
        let _a = p("fixture.rs:281:36 closure");
        ctx_thread_c(ctx_s)
    });
    let ctx_j = ctx_h.join();
    let ctx_r = ctx_j.unwrap();
    sink(ctx_r);
}

async fn ctrl_1_mpsc_leaf(n: i64) -> i64 {
    let _a = p("fixture.rs:290:10 ctrl_1_mpsc_leaf");
    n
}

// Pending once (ctrl_1_mpsc_Yield, from the template), so the value b is held in the future's state across the await point.
async fn ctrl_1_mpsc_held(n: i64) -> i64 {
    let _a = p("fixture.rs:296:10 ctrl_1_mpsc_held");
    let _y = ctrl_1_mpsc_Yield { ready: false }.await;
    n
}

fn ctrl_1_mpsc_block_on<F: std::future::Future>(fut: F) -> F::Output {
    let _a = p("fixture.rs:302:4 ctrl_1_mpsc_block_on");
    let mut pinned = Box::pin(fut);
    let mut cx = std::task::Context::from_waker(std::task::Waker::noop());
    loop {
        if let std::task::Poll::Ready(v) = std::future::Future::poll(pinned.as_mut(), &mut cx) {
            return v;
        }
    }
}

#[allow(non_camel_case_types)]
struct ctrl_1_mpsc_Yield {
    ready: bool,
}

impl std::future::Future for ctrl_1_mpsc_Yield {
    type Output = i32;
    fn poll(mut self: std::pin::Pin<&mut Self>, _cx: &mut std::task::Context<'_>) -> std::task::Poll<i32> {
        let _a = p("fixture.rs:320:8 ctrl_1_mpsc_Yield_poll");
        if self.ready {
            return std::task::Poll::Ready(7);
        }
        self.ready = true;
        std::task::Poll::Pending
    }
}

pub fn ctx_mpsc_c(ctx_src: i64) -> i64 {
    let _a = p("fixture.rs:330:8 ctx_mpsc_c");
    let a: i64 = 10;
    let b: i64 = 20;
    let u: i64 = ctx_src;
    let unused = ctrl_1_mpsc_leaf(u);
    let fut = async move {
        let one = ctrl_1_mpsc_leaf(a).await;
        let two = ctrl_1_mpsc_held(b).await;
        if crate::rt::d() { one } else { two }
    };
    let r = ctrl_1_mpsc_block_on(fut);
    r
}

pub fn ctrl_1_mpsc() {
    let _a = p("fixture.rs:345:8 ctrl_1_mpsc");
    let ctx_s = source();
    let ctx_ch = std::sync::mpsc::channel::<i64>();
    let ctx_tx = ctx_ch.0;
    let ctx_rx = ctx_ch.1;
    let ctx_h = std::thread::spawn(move || {
        let _a = p("fixture.rs:351:36 closure");
        let ctx_v = ctx_mpsc_c(ctx_s);
        let ctx_sent = ctx_tx.send(ctx_v);
        ctx_sent.unwrap();
    });
    let ctx_got = ctx_rx.recv();
    let ctx_r = ctx_got.unwrap();
    let ctx_j = ctx_h.join();
    ctx_j.unwrap();
    sink(ctx_r);
}

async fn ctrl_1_scope_leaf(n: i64) -> i64 {
    let _a = p("fixture.rs:364:10 ctrl_1_scope_leaf");
    n
}

// Pending once (ctrl_1_scope_Yield, from the template), so the value b is held in the future's state across the await point.
async fn ctrl_1_scope_held(n: i64) -> i64 {
    let _a = p("fixture.rs:370:10 ctrl_1_scope_held");
    let _y = ctrl_1_scope_Yield { ready: false }.await;
    n
}

fn ctrl_1_scope_block_on<F: std::future::Future>(fut: F) -> F::Output {
    let _a = p("fixture.rs:376:4 ctrl_1_scope_block_on");
    let mut pinned = Box::pin(fut);
    let mut cx = std::task::Context::from_waker(std::task::Waker::noop());
    loop {
        if let std::task::Poll::Ready(v) = std::future::Future::poll(pinned.as_mut(), &mut cx) {
            return v;
        }
    }
}

#[allow(non_camel_case_types)]
struct ctrl_1_scope_Yield {
    ready: bool,
}

impl std::future::Future for ctrl_1_scope_Yield {
    type Output = i32;
    fn poll(mut self: std::pin::Pin<&mut Self>, _cx: &mut std::task::Context<'_>) -> std::task::Poll<i32> {
        let _a = p("fixture.rs:394:8 ctrl_1_scope_Yield_poll");
        if self.ready {
            return std::task::Poll::Ready(7);
        }
        self.ready = true;
        std::task::Poll::Pending
    }
}

pub fn ctx_scope_c(ctx_src: i64) -> i64 {
    let _a = p("fixture.rs:404:8 ctx_scope_c");
    let a: i64 = 10;
    let b: i64 = 20;
    let u: i64 = ctx_src;
    let unused = ctrl_1_scope_leaf(u);
    let fut = async move {
        let one = ctrl_1_scope_leaf(a).await;
        let two = ctrl_1_scope_held(b).await;
        if crate::rt::d() { one } else { two }
    };
    let r = ctrl_1_scope_block_on(fut);
    r
}

pub fn ctrl_1_scope() {
    let _a = p("fixture.rs:419:8 ctrl_1_scope");
    let ctx_s = source();
    let ctx_r = std::thread::scope(|s| -> i64 {
        let _a = p("fixture.rs:422:37 closure");
        let ctx_h = s.spawn(|| -> i64 {
            let _a = p("fixture.rs:424:29 closure");
            ctx_scope_c(ctx_s)
        });
        let ctx_j = ctx_h.join();
        ctx_j.unwrap()
    });
    sink(ctx_r);
}
