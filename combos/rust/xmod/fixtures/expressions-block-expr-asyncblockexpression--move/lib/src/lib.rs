#![allow(dead_code, unused_imports, unused_variables)]

pub use rivus_bench_rt::rt; // a body that says `crate::rt::..` finds it here, as in the fixture's crate
use rivus_bench_rt::rt::{p, sink, sink_string};

fn flow_move_capture_xmod_block_on<F: std::future::Future>(fut: F) -> F::Output {
    let _a = p("lib/src/lib.rs:6:4 flow_move_capture_xmod_block_on");
    let mut pinned = Box::pin(fut);
    let mut cx = std::task::Context::from_waker(std::task::Waker::noop());
    loop {
        if let std::task::Poll::Ready(v) = std::future::Future::poll(pinned.as_mut(), &mut cx) {
            return v;
        }
    }
}

pub fn ctx_xmod_e(ctx_src: i64) {
    let _a = p("lib/src/lib.rs:17:8 ctx_xmod_e");
    let mut x: i64 = ctx_src;
    let w: i64 = 20;
    let fut = async move { x.clone() };
    x = w;
    let kept = x;
    let r = flow_move_capture_xmod_block_on(fut);
    sink(r);
}

fn ctrl_1_xmod_block_on<F: std::future::Future>(fut: F) -> F::Output {
    let _a = p("lib/src/lib.rs:28:4 ctrl_1_xmod_block_on");
    let mut pinned = Box::pin(fut);
    let mut cx = std::task::Context::from_waker(std::task::Waker::noop());
    loop {
        if let std::task::Poll::Ready(v) = std::future::Future::poll(pinned.as_mut(), &mut cx) {
            return v;
        }
    }
}

pub fn ctx_xmod_c(ctx_src: i64) {
    let _a = p("lib/src/lib.rs:39:8 ctx_xmod_c");
    let mut x: i64 = 10;
    let w: i64 = ctx_src;
    let fut = async move { x.clone() };
    x = w;
    let kept = x;
    let r = ctrl_1_xmod_block_on(fut);
    sink(r);
}

fn flow_move_capture_string_xmod_block_on<F: std::future::Future>(fut: F) -> F::Output {
    let _a = p("lib/src/lib.rs:50:4 flow_move_capture_string_xmod_block_on");
    let mut pinned = Box::pin(fut);
    let mut cx = std::task::Context::from_waker(std::task::Waker::noop());
    loop {
        if let std::task::Poll::Ready(v) = std::future::Future::poll(pinned.as_mut(), &mut cx) {
            return v;
        }
    }
}

pub fn ctx_xmod_se(ctx_src: String) {
    let _a = p("lib/src/lib.rs:61:8 ctx_xmod_se");
    let mut x: String = ctx_src;
    let w: String = "c20".to_string();
    let fut = async move { x.clone() };
    x = w;
    let kept = x;
    let r = flow_move_capture_string_xmod_block_on(fut);
    sink_string(r);
}

fn ctrl_2_xmod_block_on<F: std::future::Future>(fut: F) -> F::Output {
    let _a = p("lib/src/lib.rs:72:4 ctrl_2_xmod_block_on");
    let mut pinned = Box::pin(fut);
    let mut cx = std::task::Context::from_waker(std::task::Waker::noop());
    loop {
        if let std::task::Poll::Ready(v) = std::future::Future::poll(pinned.as_mut(), &mut cx) {
            return v;
        }
    }
}

pub fn ctx_xmod_sc(ctx_src: String) {
    let _a = p("lib/src/lib.rs:83:8 ctx_xmod_sc");
    let mut x: String = "c10".to_string();
    let w: String = ctx_src;
    let fut = async move { x.clone() };
    x = w;
    let kept = x;
    let r = ctrl_2_xmod_block_on(fut);
    sink_string(r);
}
