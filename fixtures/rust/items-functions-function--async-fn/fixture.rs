use crate::rt::{p, t};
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

async fn step(n: i32) -> i32 {
    let _a = p("fixture.rs:41:10 step");
    t(2);
    n + 1
}

pub fn fixture() {
    let _a = p("fixture.rs:47:8 fixture");
    t(1);
    let fut = step(1);
    let r = block_on(fut);
    t(100 + r);
    t(9);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{sink, source};

async fn flow_async_arg_step(n: i64) -> i64 {
    let _a = p("fixture.rs:60:10 flow_async_arg_step");
    n + 1
}

pub fn flow_async_arg() {
    let _a = p("fixture.rs:65:8 flow_async_arg");
    let mut x: i64 = source();
    let w: i64 = 20;
    let fut = flow_async_arg_step(x);
    x = w;
    let kept = x;
    let r = block_on(fut);
    sink(r);
}

async fn ctrl_1_step(n: i64) -> i64 {
    let _a = p("fixture.rs:76:10 ctrl_1_step");
    n + 1
}

pub fn ctrl_1() {
    let _a = p("fixture.rs:81:8 ctrl_1");
    let mut x: i64 = 10;
    let w: i64 = source();
    let fut = ctrl_1_step(x);
    x = w;
    let kept = x;
    let r = block_on(fut);
    sink(r);
}
