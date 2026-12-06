use crate::rt::{d, p, t};
use std::future::Future;
use std::pin::Pin;
use std::task::{Context, Poll, Waker};

// A hand-written executor on the one thread: the waker does nothing, so a future that is pending is polled again at once.
fn block_on<F: Future>(fut: F) -> F::Output {
    let _a = p("fixture.rs:7:4 block_on");
    t(10);
    let mut pinned = Box::pin(fut);
    let waker = Waker::noop();
    let mut cx = Context::from_waker(waker);
    loop {
        t(12);
        let this = pinned.as_mut();
        let step = this.poll(&mut cx);
        if let Poll::Ready(v) = step {
            return v;
        }
    }
}

// A future written in the fixture: pending on the first poll, ready on the second.
struct Yield {
    ready: bool,
}

impl Future for Yield {
    type Output = i32;
    fn poll(mut self: Pin<&mut Self>, _cx: &mut Context<'_>) -> Poll<i32> {
        let _a = p("fixture.rs:30:8 poll");
        t(11);
        if self.ready {
            return Poll::Ready(7);
        }
        self.ready = true;
        Poll::Pending
    }
}

// An async fn that is ready at once: awaiting it polls it, and it runs to its end.
async fn leaf(n: i32) -> i32 {
    let _a = p("fixture.rs:42:10 leaf");
    t(5);
    n * 2
}

// The await points, in order: leaf (never pending), then a future that is pending once, then (if d()) a second one.
async fn step(n: i32) -> i32 {
    let _a = p("fixture.rs:49:10 step");
    t(2);
    let first = leaf(n).await;
    t(6);
    let got = Yield { ready: false }.await;
    t(3);
    if d() {
        let more = Yield { ready: false }.await;
        t(4);
        return first + got + more;
    }
    first + got
}

pub fn fixture() {
    let _a = p("fixture.rs:64:8 fixture");
    t(1);
    let fut = step(1);
    let r = block_on(fut);
    t(100 + r);
    t(9);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{sink, sink_string, source, source_string};

async fn flow_await_output_leaf(n: i64) -> i64 {
    let _a = p("fixture.rs:77:10 flow_await_output_leaf");
    n
}

// Pending once (Yield, from the template), so the value b is held in the future's state across the await point.
async fn flow_await_output_held(n: i64) -> i64 {
    let _a = p("fixture.rs:83:10 flow_await_output_held");
    let _y = Yield { ready: false }.await;
    n
}

pub fn flow_await_output() {
    let _a = p("fixture.rs:89:8 flow_await_output");
    let a: i64 = source();
    let b: i64 = 20;
    let u: i64 = 30;
    let unused = flow_await_output_leaf(u);
    let fut = async move {
        let one = flow_await_output_leaf(a).await;
        let two = flow_await_output_held(b).await;
        if crate::rt::d() { one } else { two }
    };
    let r = block_on(fut);
    sink(r);
}

async fn flow_await_pending_leaf(n: i64) -> i64 {
    let _a = p("fixture.rs:104:10 flow_await_pending_leaf");
    n
}

// Pending once (Yield, from the template), so the value b is held in the future's state across the await point.
async fn flow_await_pending_held(n: i64) -> i64 {
    let _a = p("fixture.rs:110:10 flow_await_pending_held");
    let _y = Yield { ready: false }.await;
    n
}

pub fn flow_await_pending() {
    let _a = p("fixture.rs:116:8 flow_await_pending");
    let a: i64 = 10;
    let b: i64 = source();
    let u: i64 = 30;
    let unused = flow_await_pending_leaf(u);
    let fut = async move {
        let one = flow_await_pending_leaf(a).await;
        let two = flow_await_pending_held(b).await;
        if crate::rt::d() { one } else { two }
    };
    let r = block_on(fut);
    sink(r);
}

async fn flow_await_output_string_leaf(n: String) -> String {
    let _a = p("fixture.rs:131:10 flow_await_output_string_leaf");
    n
}

// Pending once (Yield, from the template), so the value b is held in the future's state across the await point.
async fn flow_await_output_string_held(n: String) -> String {
    let _a = p("fixture.rs:137:10 flow_await_output_string_held");
    let _y = Yield { ready: false }.await;
    n
}

pub fn flow_await_output_string() {
    let _a = p("fixture.rs:143:8 flow_await_output_string");
    let a: String = source_string();
    let b: String = "c20".to_string();
    let u: String = "c30".to_string();
    let unused = flow_await_output_string_leaf(u);
    let fut = async move {
        let one = flow_await_output_string_leaf(a).await;
        let two = flow_await_output_string_held(b).await;
        if crate::rt::d() { one } else { two }
    };
    let r = block_on(fut);
    sink_string(r);
}

async fn flow_await_pending_string_leaf(n: String) -> String {
    let _a = p("fixture.rs:158:10 flow_await_pending_string_leaf");
    n
}

// Pending once (Yield, from the template), so the value b is held in the future's state across the await point.
async fn flow_await_pending_string_held(n: String) -> String {
    let _a = p("fixture.rs:164:10 flow_await_pending_string_held");
    let _y = Yield { ready: false }.await;
    n
}

pub fn flow_await_pending_string() {
    let _a = p("fixture.rs:170:8 flow_await_pending_string");
    let a: String = "c10".to_string();
    let b: String = source_string();
    let u: String = "c30".to_string();
    let unused = flow_await_pending_string_leaf(u);
    let fut = async move {
        let one = flow_await_pending_string_leaf(a).await;
        let two = flow_await_pending_string_held(b).await;
        if crate::rt::d() { one } else { two }
    };
    let r = block_on(fut);
    sink_string(r);
}

async fn ctrl_1_leaf(n: i64) -> i64 {
    let _a = p("fixture.rs:185:10 ctrl_1_leaf");
    n
}

// Pending once (Yield, from the template), so the value b is held in the future's state across the await point.
async fn ctrl_1_held(n: i64) -> i64 {
    let _a = p("fixture.rs:191:10 ctrl_1_held");
    let _y = Yield { ready: false }.await;
    n
}

pub fn ctrl_1() {
    let _a = p("fixture.rs:197:8 ctrl_1");
    let a: i64 = 10;
    let b: i64 = 20;
    let u: i64 = source();
    let unused = ctrl_1_leaf(u);
    let fut = async move {
        let one = ctrl_1_leaf(a).await;
        let two = ctrl_1_held(b).await;
        if crate::rt::d() { one } else { two }
    };
    let r = block_on(fut);
    sink(r);
}

async fn ctrl_2_leaf(n: String) -> String {
    let _a = p("fixture.rs:212:10 ctrl_2_leaf");
    n
}

// Pending once (Yield, from the template), so the value b is held in the future's state across the await point.
async fn ctrl_2_held(n: String) -> String {
    let _a = p("fixture.rs:218:10 ctrl_2_held");
    let _y = Yield { ready: false }.await;
    n
}

pub fn ctrl_2() {
    let _a = p("fixture.rs:224:8 ctrl_2");
    let a: String = "c10".to_string();
    let b: String = "c20".to_string();
    let u: String = source_string();
    let unused = ctrl_2_leaf(u);
    let fut = async move {
        let one = ctrl_2_leaf(a).await;
        let two = ctrl_2_held(b).await;
        if crate::rt::d() { one } else { two }
    };
    let r = block_on(fut);
    sink_string(r);
}
