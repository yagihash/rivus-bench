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

async fn fl_double(a: i64) -> i64 { a * 2 }

fn fl_run<F: std::future::Future>(f: F) -> F::Output {
    let _a = p("fixture.rs:62:4 fl_run");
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

pub fn flow_arg() {
    let _a = p("fixture.rs:76:8 flow_arg");
    let a: i64 = source();
    let u: i64 = 20;
    let fut = fl_double(a);
    let r = fl_run(fut);
    sink(r);
}

pub fn ctrl_1() {
    let _a = p("fixture.rs:85:8 ctrl_1");
    let a: i64 = 10;
    let u: i64 = source();
    let fut = fl_double(a);
    let r = fl_run(fut);
    sink(r);
}
