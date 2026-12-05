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
