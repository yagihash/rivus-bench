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

pub fn fixture() {
    let _a = p("fixture.rs:41:8 fixture");
    t(1);
    let n = 5;
    let fut = async move {
        let _a = p("fixture.rs:45:15 block");
        t(2);
        n + 1
    };
    let r = block_on(fut);
    t(100 + r);
    t(9);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{sink, sink_string, source, source_string};

pub fn flow_move_capture() {
    let _a = p("fixture.rs:59:8 flow_move_capture");
    let mut x: i64 = source();
    let w: i64 = 20;
    let fut = async move { x.clone() };
    x = w;
    let kept = x;
    let r = block_on(fut);
    sink(r);
}

pub fn flow_move_capture_string() {
    let _a = p("fixture.rs:70:8 flow_move_capture_string");
    let mut x: String = source_string();
    let w: String = "c20".to_string();
    let fut = async move { x.clone() };
    x = w;
    let kept = x;
    let r = block_on(fut);
    sink_string(r);
}

pub fn ctrl_1() {
    let _a = p("fixture.rs:81:8 ctrl_1");
    let mut x: i64 = 10;
    let w: i64 = source();
    let fut = async move { x.clone() };
    x = w;
    let kept = x;
    let r = block_on(fut);
    sink(r);
}

pub fn ctrl_2() {
    let _a = p("fixture.rs:92:8 ctrl_2");
    let mut x: String = "c10".to_string();
    let w: String = source_string();
    let fut = async move { x.clone() };
    x = w;
    let kept = x;
    let r = block_on(fut);
    sink_string(r);
}
