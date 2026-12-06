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

use crate::rt::{sink, sink_string, source, source_string};

async fn flow_arg_id(a: i64) -> i64 { a }

fn flow_arg_run<F: std::future::Future>(f: F) -> F::Output {
    let _a = p("fixture.rs:62:4 flow_arg_run");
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
    let fut = flow_arg_id(a);
    let r = flow_arg_run(fut);
    sink(r);
}

async fn flow_arg_string_id(a: String) -> String { a }

fn flow_arg_string_run<F: std::future::Future>(f: F) -> F::Output {
    let _a = p("fixture.rs:87:4 flow_arg_string_run");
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

pub fn flow_arg_string() {
    let _a = p("fixture.rs:101:8 flow_arg_string");
    let a: String = source_string();
    let u: String = "c20".to_string();
    let fut = flow_arg_string_id(a);
    let r = flow_arg_string_run(fut);
    sink_string(r);
}

async fn ctrl_1_id(a: i64) -> i64 { a }

fn ctrl_1_run<F: std::future::Future>(f: F) -> F::Output {
    let _a = p("fixture.rs:112:4 ctrl_1_run");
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

pub fn ctrl_1() {
    let _a = p("fixture.rs:126:8 ctrl_1");
    let a: i64 = 10;
    let u: i64 = source();
    let fut = ctrl_1_id(a);
    let r = ctrl_1_run(fut);
    sink(r);
}

async fn ctrl_2_id(a: String) -> String { a }

fn ctrl_2_run<F: std::future::Future>(f: F) -> F::Output {
    let _a = p("fixture.rs:137:4 ctrl_2_run");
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

pub fn ctrl_2() {
    let _a = p("fixture.rs:151:8 ctrl_2");
    let a: String = "c10".to_string();
    let u: String = source_string();
    let fut = ctrl_2_id(a);
    let r = ctrl_2_run(fut);
    sink_string(r);
}
