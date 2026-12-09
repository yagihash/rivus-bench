use crate::rt::{p, t};

pub fn fixture() {
    let _a = p("fixture.rs:3:8 fixture");
    t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{d, sink, sink_string, source, source_string};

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

pub fn ctx_thread_e(ctx_src: i64) {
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
    sink(r);
}

pub fn flow_await_output_thread() {
    let _a = p("fixture.rs:67:8 flow_await_output_thread");
    let ctx_s = source();
    let ctx_h = std::thread::spawn(move || {
        let _a = p("fixture.rs:70:36 closure");
        ctx_thread_e(ctx_s);
    });
    let ctx_r = ctx_h.join();
    ctx_r.unwrap();
}

async fn flow_await_output_mpsc_leaf(n: i64) -> i64 {
    let _a = p("fixture.rs:78:10 flow_await_output_mpsc_leaf");
    n
}

// Pending once (flow_await_output_mpsc_Yield, from the template), so the value b is held in the future's state across the await point.
async fn flow_await_output_mpsc_held(n: i64) -> i64 {
    let _a = p("fixture.rs:84:10 flow_await_output_mpsc_held");
    let _y = flow_await_output_mpsc_Yield { ready: false }.await;
    n
}

fn flow_await_output_mpsc_block_on<F: std::future::Future>(fut: F) -> F::Output {
    let _a = p("fixture.rs:90:4 flow_await_output_mpsc_block_on");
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
        let _a = p("fixture.rs:108:8 flow_await_output_mpsc_Yield_poll");
        if self.ready {
            return std::task::Poll::Ready(7);
        }
        self.ready = true;
        std::task::Poll::Pending
    }
}

pub fn ctx_mpsc_e(ctx_src: i64) {
    let _a = p("fixture.rs:118:8 ctx_mpsc_e");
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
    sink(r);
}

pub fn flow_await_output_mpsc() {
    let _a = p("fixture.rs:133:8 flow_await_output_mpsc");
    let ctx_s = source();
    let ctx_ch = std::sync::mpsc::channel::<i64>();
    let ctx_tx = ctx_ch.0;
    let ctx_rx = ctx_ch.1;
    let ctx_h = std::thread::spawn(move || {
        let _a = p("fixture.rs:139:36 closure");
        let ctx_sent = ctx_tx.send(ctx_s);
        ctx_sent.unwrap();
    });
    let ctx_got = ctx_rx.recv();
    let ctx_v = ctx_got.unwrap();
    let ctx_r = ctx_h.join();
    ctx_r.unwrap();
    ctx_mpsc_e(ctx_v);
}

async fn flow_await_output_scope_leaf(n: i64) -> i64 {
    let _a = p("fixture.rs:151:10 flow_await_output_scope_leaf");
    n
}

// Pending once (flow_await_output_scope_Yield, from the template), so the value b is held in the future's state across the await point.
async fn flow_await_output_scope_held(n: i64) -> i64 {
    let _a = p("fixture.rs:157:10 flow_await_output_scope_held");
    let _y = flow_await_output_scope_Yield { ready: false }.await;
    n
}

fn flow_await_output_scope_block_on<F: std::future::Future>(fut: F) -> F::Output {
    let _a = p("fixture.rs:163:4 flow_await_output_scope_block_on");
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
        let _a = p("fixture.rs:181:8 flow_await_output_scope_Yield_poll");
        if self.ready {
            return std::task::Poll::Ready(7);
        }
        self.ready = true;
        std::task::Poll::Pending
    }
}

pub fn ctx_scope_e(ctx_src: i64) {
    let _a = p("fixture.rs:191:8 ctx_scope_e");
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
    sink(r);
}

pub fn flow_await_output_scope() {
    let _a = p("fixture.rs:206:8 flow_await_output_scope");
    let ctx_s = source();
    std::thread::scope(|s| {
        let _a = p("fixture.rs:209:25 closure");
        let ctx_h = s.spawn(|| {
            let _a = p("fixture.rs:211:29 closure");
            ctx_scope_e(ctx_s);
        });
        let ctx_r = ctx_h.join();
        ctx_r.unwrap();
    });
}

async fn ctrl_1_thread_leaf(n: i64) -> i64 {
    let _a = p("fixture.rs:220:10 ctrl_1_thread_leaf");
    n
}

// Pending once (ctrl_1_thread_Yield, from the template), so the value b is held in the future's state across the await point.
async fn ctrl_1_thread_held(n: i64) -> i64 {
    let _a = p("fixture.rs:226:10 ctrl_1_thread_held");
    let _y = ctrl_1_thread_Yield { ready: false }.await;
    n
}

fn ctrl_1_thread_block_on<F: std::future::Future>(fut: F) -> F::Output {
    let _a = p("fixture.rs:232:4 ctrl_1_thread_block_on");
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
        let _a = p("fixture.rs:250:8 ctrl_1_thread_Yield_poll");
        if self.ready {
            return std::task::Poll::Ready(7);
        }
        self.ready = true;
        std::task::Poll::Pending
    }
}

pub fn ctx_thread_c(ctx_src: i64) {
    let _a = p("fixture.rs:260:8 ctx_thread_c");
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
    sink(r);
}

pub fn ctrl_1_thread() {
    let _a = p("fixture.rs:275:8 ctrl_1_thread");
    let ctx_s = source();
    let ctx_h = std::thread::spawn(move || {
        let _a = p("fixture.rs:278:36 closure");
        ctx_thread_c(ctx_s);
    });
    let ctx_r = ctx_h.join();
    ctx_r.unwrap();
}

async fn ctrl_1_mpsc_leaf(n: i64) -> i64 {
    let _a = p("fixture.rs:286:10 ctrl_1_mpsc_leaf");
    n
}

// Pending once (ctrl_1_mpsc_Yield, from the template), so the value b is held in the future's state across the await point.
async fn ctrl_1_mpsc_held(n: i64) -> i64 {
    let _a = p("fixture.rs:292:10 ctrl_1_mpsc_held");
    let _y = ctrl_1_mpsc_Yield { ready: false }.await;
    n
}

fn ctrl_1_mpsc_block_on<F: std::future::Future>(fut: F) -> F::Output {
    let _a = p("fixture.rs:298:4 ctrl_1_mpsc_block_on");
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
        let _a = p("fixture.rs:316:8 ctrl_1_mpsc_Yield_poll");
        if self.ready {
            return std::task::Poll::Ready(7);
        }
        self.ready = true;
        std::task::Poll::Pending
    }
}

pub fn ctx_mpsc_c(ctx_src: i64) {
    let _a = p("fixture.rs:326:8 ctx_mpsc_c");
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
    sink(r);
}

pub fn ctrl_1_mpsc() {
    let _a = p("fixture.rs:341:8 ctrl_1_mpsc");
    let ctx_s = source();
    let ctx_ch = std::sync::mpsc::channel::<i64>();
    let ctx_tx = ctx_ch.0;
    let ctx_rx = ctx_ch.1;
    let ctx_h = std::thread::spawn(move || {
        let _a = p("fixture.rs:347:36 closure");
        let ctx_sent = ctx_tx.send(ctx_s);
        ctx_sent.unwrap();
    });
    let ctx_got = ctx_rx.recv();
    let ctx_v = ctx_got.unwrap();
    let ctx_r = ctx_h.join();
    ctx_r.unwrap();
    ctx_mpsc_c(ctx_v);
}

async fn ctrl_1_scope_leaf(n: i64) -> i64 {
    let _a = p("fixture.rs:359:10 ctrl_1_scope_leaf");
    n
}

// Pending once (ctrl_1_scope_Yield, from the template), so the value b is held in the future's state across the await point.
async fn ctrl_1_scope_held(n: i64) -> i64 {
    let _a = p("fixture.rs:365:10 ctrl_1_scope_held");
    let _y = ctrl_1_scope_Yield { ready: false }.await;
    n
}

fn ctrl_1_scope_block_on<F: std::future::Future>(fut: F) -> F::Output {
    let _a = p("fixture.rs:371:4 ctrl_1_scope_block_on");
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
        let _a = p("fixture.rs:389:8 ctrl_1_scope_Yield_poll");
        if self.ready {
            return std::task::Poll::Ready(7);
        }
        self.ready = true;
        std::task::Poll::Pending
    }
}

pub fn ctx_scope_c(ctx_src: i64) {
    let _a = p("fixture.rs:399:8 ctx_scope_c");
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
    sink(r);
}

pub fn ctrl_1_scope() {
    let _a = p("fixture.rs:414:8 ctrl_1_scope");
    let ctx_s = source();
    std::thread::scope(|s| {
        let _a = p("fixture.rs:417:25 closure");
        let ctx_h = s.spawn(|| {
            let _a = p("fixture.rs:419:29 closure");
            ctx_scope_c(ctx_s);
        });
        let ctx_r = ctx_h.join();
        ctx_r.unwrap();
    });
}

async fn flow_await_output_string_thread_leaf(n: String) -> String {
    let _a = p("fixture.rs:428:10 flow_await_output_string_thread_leaf");
    n
}

// Pending once (flow_await_output_string_thread_Yield, from the template), so the value b is held in the future's state across the await point.
async fn flow_await_output_string_thread_held(n: String) -> String {
    let _a = p("fixture.rs:434:10 flow_await_output_string_thread_held");
    let _y = flow_await_output_string_thread_Yield { ready: false }.await;
    n
}

fn flow_await_output_string_thread_block_on<F: std::future::Future>(fut: F) -> F::Output {
    let _a = p("fixture.rs:440:4 flow_await_output_string_thread_block_on");
    let mut pinned = Box::pin(fut);
    let mut cx = std::task::Context::from_waker(std::task::Waker::noop());
    loop {
        if let std::task::Poll::Ready(v) = std::future::Future::poll(pinned.as_mut(), &mut cx) {
            return v;
        }
    }
}

#[allow(non_camel_case_types)]
struct flow_await_output_string_thread_Yield {
    ready: bool,
}

impl std::future::Future for flow_await_output_string_thread_Yield {
    type Output = i32;
    fn poll(mut self: std::pin::Pin<&mut Self>, _cx: &mut std::task::Context<'_>) -> std::task::Poll<i32> {
        let _a = p("fixture.rs:458:8 flow_await_output_string_thread_Yield_poll");
        if self.ready {
            return std::task::Poll::Ready(7);
        }
        self.ready = true;
        std::task::Poll::Pending
    }
}

pub fn ctx_thread_se(ctx_src: String) {
    let _a = p("fixture.rs:468:8 ctx_thread_se");
    let a: String = ctx_src;
    let b: String = "c20".to_string();
    let u: String = "c30".to_string();
    let unused = flow_await_output_string_thread_leaf(u);
    let fut = async move {
        let one = flow_await_output_string_thread_leaf(a).await;
        let two = flow_await_output_string_thread_held(b).await;
        if crate::rt::d() { one } else { two }
    };
    let r = flow_await_output_string_thread_block_on(fut);
    sink_string(r);
}

pub fn flow_await_output_string_thread() {
    let _a = p("fixture.rs:483:8 flow_await_output_string_thread");
    let ctx_s = source_string();
    let ctx_h = std::thread::spawn(move || {
        let _a = p("fixture.rs:486:36 closure");
        ctx_thread_se(ctx_s);
    });
    let ctx_r = ctx_h.join();
    ctx_r.unwrap();
}

async fn flow_await_output_string_mpsc_leaf(n: String) -> String {
    let _a = p("fixture.rs:494:10 flow_await_output_string_mpsc_leaf");
    n
}

// Pending once (flow_await_output_string_mpsc_Yield, from the template), so the value b is held in the future's state across the await point.
async fn flow_await_output_string_mpsc_held(n: String) -> String {
    let _a = p("fixture.rs:500:10 flow_await_output_string_mpsc_held");
    let _y = flow_await_output_string_mpsc_Yield { ready: false }.await;
    n
}

fn flow_await_output_string_mpsc_block_on<F: std::future::Future>(fut: F) -> F::Output {
    let _a = p("fixture.rs:506:4 flow_await_output_string_mpsc_block_on");
    let mut pinned = Box::pin(fut);
    let mut cx = std::task::Context::from_waker(std::task::Waker::noop());
    loop {
        if let std::task::Poll::Ready(v) = std::future::Future::poll(pinned.as_mut(), &mut cx) {
            return v;
        }
    }
}

#[allow(non_camel_case_types)]
struct flow_await_output_string_mpsc_Yield {
    ready: bool,
}

impl std::future::Future for flow_await_output_string_mpsc_Yield {
    type Output = i32;
    fn poll(mut self: std::pin::Pin<&mut Self>, _cx: &mut std::task::Context<'_>) -> std::task::Poll<i32> {
        let _a = p("fixture.rs:524:8 flow_await_output_string_mpsc_Yield_poll");
        if self.ready {
            return std::task::Poll::Ready(7);
        }
        self.ready = true;
        std::task::Poll::Pending
    }
}

pub fn ctx_mpsc_se(ctx_src: String) {
    let _a = p("fixture.rs:534:8 ctx_mpsc_se");
    let a: String = ctx_src;
    let b: String = "c20".to_string();
    let u: String = "c30".to_string();
    let unused = flow_await_output_string_mpsc_leaf(u);
    let fut = async move {
        let one = flow_await_output_string_mpsc_leaf(a).await;
        let two = flow_await_output_string_mpsc_held(b).await;
        if crate::rt::d() { one } else { two }
    };
    let r = flow_await_output_string_mpsc_block_on(fut);
    sink_string(r);
}

pub fn flow_await_output_string_mpsc() {
    let _a = p("fixture.rs:549:8 flow_await_output_string_mpsc");
    let ctx_s = source_string();
    let ctx_ch = std::sync::mpsc::channel::<String>();
    let ctx_tx = ctx_ch.0;
    let ctx_rx = ctx_ch.1;
    let ctx_h = std::thread::spawn(move || {
        let _a = p("fixture.rs:555:36 closure");
        let ctx_sent = ctx_tx.send(ctx_s);
        ctx_sent.unwrap();
    });
    let ctx_got = ctx_rx.recv();
    let ctx_v = ctx_got.unwrap();
    let ctx_r = ctx_h.join();
    ctx_r.unwrap();
    ctx_mpsc_se(ctx_v);
}

async fn flow_await_output_string_scope_leaf(n: String) -> String {
    let _a = p("fixture.rs:567:10 flow_await_output_string_scope_leaf");
    n
}

// Pending once (flow_await_output_string_scope_Yield, from the template), so the value b is held in the future's state across the await point.
async fn flow_await_output_string_scope_held(n: String) -> String {
    let _a = p("fixture.rs:573:10 flow_await_output_string_scope_held");
    let _y = flow_await_output_string_scope_Yield { ready: false }.await;
    n
}

fn flow_await_output_string_scope_block_on<F: std::future::Future>(fut: F) -> F::Output {
    let _a = p("fixture.rs:579:4 flow_await_output_string_scope_block_on");
    let mut pinned = Box::pin(fut);
    let mut cx = std::task::Context::from_waker(std::task::Waker::noop());
    loop {
        if let std::task::Poll::Ready(v) = std::future::Future::poll(pinned.as_mut(), &mut cx) {
            return v;
        }
    }
}

#[allow(non_camel_case_types)]
struct flow_await_output_string_scope_Yield {
    ready: bool,
}

impl std::future::Future for flow_await_output_string_scope_Yield {
    type Output = i32;
    fn poll(mut self: std::pin::Pin<&mut Self>, _cx: &mut std::task::Context<'_>) -> std::task::Poll<i32> {
        let _a = p("fixture.rs:597:8 flow_await_output_string_scope_Yield_poll");
        if self.ready {
            return std::task::Poll::Ready(7);
        }
        self.ready = true;
        std::task::Poll::Pending
    }
}

pub fn ctx_scope_se(ctx_src: String) {
    let _a = p("fixture.rs:607:8 ctx_scope_se");
    let a: String = ctx_src;
    let b: String = "c20".to_string();
    let u: String = "c30".to_string();
    let unused = flow_await_output_string_scope_leaf(u);
    let fut = async move {
        let one = flow_await_output_string_scope_leaf(a).await;
        let two = flow_await_output_string_scope_held(b).await;
        if crate::rt::d() { one } else { two }
    };
    let r = flow_await_output_string_scope_block_on(fut);
    sink_string(r);
}

pub fn flow_await_output_string_scope() {
    let _a = p("fixture.rs:622:8 flow_await_output_string_scope");
    let ctx_s = source_string();
    std::thread::scope(|s| {
        let _a = p("fixture.rs:625:25 closure");
        let ctx_h = s.spawn(|| {
            let _a = p("fixture.rs:627:29 closure");
            ctx_scope_se(ctx_s);
        });
        let ctx_r = ctx_h.join();
        ctx_r.unwrap();
    });
}

async fn ctrl_2_thread_leaf(n: String) -> String {
    let _a = p("fixture.rs:636:10 ctrl_2_thread_leaf");
    n
}

// Pending once (ctrl_2_thread_Yield, from the template), so the value b is held in the future's state across the await point.
async fn ctrl_2_thread_held(n: String) -> String {
    let _a = p("fixture.rs:642:10 ctrl_2_thread_held");
    let _y = ctrl_2_thread_Yield { ready: false }.await;
    n
}

fn ctrl_2_thread_block_on<F: std::future::Future>(fut: F) -> F::Output {
    let _a = p("fixture.rs:648:4 ctrl_2_thread_block_on");
    let mut pinned = Box::pin(fut);
    let mut cx = std::task::Context::from_waker(std::task::Waker::noop());
    loop {
        if let std::task::Poll::Ready(v) = std::future::Future::poll(pinned.as_mut(), &mut cx) {
            return v;
        }
    }
}

#[allow(non_camel_case_types)]
struct ctrl_2_thread_Yield {
    ready: bool,
}

impl std::future::Future for ctrl_2_thread_Yield {
    type Output = i32;
    fn poll(mut self: std::pin::Pin<&mut Self>, _cx: &mut std::task::Context<'_>) -> std::task::Poll<i32> {
        let _a = p("fixture.rs:666:8 ctrl_2_thread_Yield_poll");
        if self.ready {
            return std::task::Poll::Ready(7);
        }
        self.ready = true;
        std::task::Poll::Pending
    }
}

pub fn ctx_thread_sc(ctx_src: String) {
    let _a = p("fixture.rs:676:8 ctx_thread_sc");
    let a: String = "c10".to_string();
    let b: String = "c20".to_string();
    let u: String = ctx_src;
    let unused = ctrl_2_thread_leaf(u);
    let fut = async move {
        let one = ctrl_2_thread_leaf(a).await;
        let two = ctrl_2_thread_held(b).await;
        if crate::rt::d() { one } else { two }
    };
    let r = ctrl_2_thread_block_on(fut);
    sink_string(r);
}

pub fn ctrl_2_thread() {
    let _a = p("fixture.rs:691:8 ctrl_2_thread");
    let ctx_s = source_string();
    let ctx_h = std::thread::spawn(move || {
        let _a = p("fixture.rs:694:36 closure");
        ctx_thread_sc(ctx_s);
    });
    let ctx_r = ctx_h.join();
    ctx_r.unwrap();
}

async fn ctrl_2_mpsc_leaf(n: String) -> String {
    let _a = p("fixture.rs:702:10 ctrl_2_mpsc_leaf");
    n
}

// Pending once (ctrl_2_mpsc_Yield, from the template), so the value b is held in the future's state across the await point.
async fn ctrl_2_mpsc_held(n: String) -> String {
    let _a = p("fixture.rs:708:10 ctrl_2_mpsc_held");
    let _y = ctrl_2_mpsc_Yield { ready: false }.await;
    n
}

fn ctrl_2_mpsc_block_on<F: std::future::Future>(fut: F) -> F::Output {
    let _a = p("fixture.rs:714:4 ctrl_2_mpsc_block_on");
    let mut pinned = Box::pin(fut);
    let mut cx = std::task::Context::from_waker(std::task::Waker::noop());
    loop {
        if let std::task::Poll::Ready(v) = std::future::Future::poll(pinned.as_mut(), &mut cx) {
            return v;
        }
    }
}

#[allow(non_camel_case_types)]
struct ctrl_2_mpsc_Yield {
    ready: bool,
}

impl std::future::Future for ctrl_2_mpsc_Yield {
    type Output = i32;
    fn poll(mut self: std::pin::Pin<&mut Self>, _cx: &mut std::task::Context<'_>) -> std::task::Poll<i32> {
        let _a = p("fixture.rs:732:8 ctrl_2_mpsc_Yield_poll");
        if self.ready {
            return std::task::Poll::Ready(7);
        }
        self.ready = true;
        std::task::Poll::Pending
    }
}

pub fn ctx_mpsc_sc(ctx_src: String) {
    let _a = p("fixture.rs:742:8 ctx_mpsc_sc");
    let a: String = "c10".to_string();
    let b: String = "c20".to_string();
    let u: String = ctx_src;
    let unused = ctrl_2_mpsc_leaf(u);
    let fut = async move {
        let one = ctrl_2_mpsc_leaf(a).await;
        let two = ctrl_2_mpsc_held(b).await;
        if crate::rt::d() { one } else { two }
    };
    let r = ctrl_2_mpsc_block_on(fut);
    sink_string(r);
}

pub fn ctrl_2_mpsc() {
    let _a = p("fixture.rs:757:8 ctrl_2_mpsc");
    let ctx_s = source_string();
    let ctx_ch = std::sync::mpsc::channel::<String>();
    let ctx_tx = ctx_ch.0;
    let ctx_rx = ctx_ch.1;
    let ctx_h = std::thread::spawn(move || {
        let _a = p("fixture.rs:763:36 closure");
        let ctx_sent = ctx_tx.send(ctx_s);
        ctx_sent.unwrap();
    });
    let ctx_got = ctx_rx.recv();
    let ctx_v = ctx_got.unwrap();
    let ctx_r = ctx_h.join();
    ctx_r.unwrap();
    ctx_mpsc_sc(ctx_v);
}

async fn ctrl_2_scope_leaf(n: String) -> String {
    let _a = p("fixture.rs:775:10 ctrl_2_scope_leaf");
    n
}

// Pending once (ctrl_2_scope_Yield, from the template), so the value b is held in the future's state across the await point.
async fn ctrl_2_scope_held(n: String) -> String {
    let _a = p("fixture.rs:781:10 ctrl_2_scope_held");
    let _y = ctrl_2_scope_Yield { ready: false }.await;
    n
}

fn ctrl_2_scope_block_on<F: std::future::Future>(fut: F) -> F::Output {
    let _a = p("fixture.rs:787:4 ctrl_2_scope_block_on");
    let mut pinned = Box::pin(fut);
    let mut cx = std::task::Context::from_waker(std::task::Waker::noop());
    loop {
        if let std::task::Poll::Ready(v) = std::future::Future::poll(pinned.as_mut(), &mut cx) {
            return v;
        }
    }
}

#[allow(non_camel_case_types)]
struct ctrl_2_scope_Yield {
    ready: bool,
}

impl std::future::Future for ctrl_2_scope_Yield {
    type Output = i32;
    fn poll(mut self: std::pin::Pin<&mut Self>, _cx: &mut std::task::Context<'_>) -> std::task::Poll<i32> {
        let _a = p("fixture.rs:805:8 ctrl_2_scope_Yield_poll");
        if self.ready {
            return std::task::Poll::Ready(7);
        }
        self.ready = true;
        std::task::Poll::Pending
    }
}

pub fn ctx_scope_sc(ctx_src: String) {
    let _a = p("fixture.rs:815:8 ctx_scope_sc");
    let a: String = "c10".to_string();
    let b: String = "c20".to_string();
    let u: String = ctx_src;
    let unused = ctrl_2_scope_leaf(u);
    let fut = async move {
        let one = ctrl_2_scope_leaf(a).await;
        let two = ctrl_2_scope_held(b).await;
        if crate::rt::d() { one } else { two }
    };
    let r = ctrl_2_scope_block_on(fut);
    sink_string(r);
}

pub fn ctrl_2_scope() {
    let _a = p("fixture.rs:830:8 ctrl_2_scope");
    let ctx_s = source_string();
    std::thread::scope(|s| {
        let _a = p("fixture.rs:833:25 closure");
        let ctx_h = s.spawn(|| {
            let _a = p("fixture.rs:835:29 closure");
            ctx_scope_sc(ctx_s);
        });
        let ctx_r = ctx_h.join();
        ctx_r.unwrap();
    });
}
