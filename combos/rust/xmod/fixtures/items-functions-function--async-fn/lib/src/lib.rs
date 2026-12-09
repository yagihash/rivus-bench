#![allow(dead_code, unused_imports, unused_variables)]

pub use rivus_bench_rt::rt; // a body that says `crate::rt::..` finds it here, as in the fixture's crate
use rivus_bench_rt::rt::{p, sink, sink_string};

async fn flow_arg_xmod_id(a: i64) -> i64 { a }

fn flow_arg_xmod_run<F: std::future::Future>(f: F) -> F::Output {
    let _a = p("lib/src/lib.rs:8:4 flow_arg_xmod_run");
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

pub fn ctx_xmod_e(ctx_src: i64) {
    let _a = p("lib/src/lib.rs:22:8 ctx_xmod_e");
    let a: i64 = ctx_src;
    let u: i64 = 20;
    let fut = flow_arg_xmod_id(a);
    let r = flow_arg_xmod_run(fut);
    sink(r);
}

async fn ctrl_1_xmod_id(a: i64) -> i64 { a }

fn ctrl_1_xmod_run<F: std::future::Future>(f: F) -> F::Output {
    let _a = p("lib/src/lib.rs:33:4 ctrl_1_xmod_run");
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

pub fn ctx_xmod_c(ctx_src: i64) {
    let _a = p("lib/src/lib.rs:47:8 ctx_xmod_c");
    let a: i64 = 10;
    let u: i64 = ctx_src;
    let fut = ctrl_1_xmod_id(a);
    let r = ctrl_1_xmod_run(fut);
    sink(r);
}

async fn flow_arg_string_xmod_id(a: String) -> String { a }

fn flow_arg_string_xmod_run<F: std::future::Future>(f: F) -> F::Output {
    let _a = p("lib/src/lib.rs:58:4 flow_arg_string_xmod_run");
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

pub fn ctx_xmod_se(ctx_src: String) {
    let _a = p("lib/src/lib.rs:72:8 ctx_xmod_se");
    let a: String = ctx_src;
    let u: String = "c20".to_string();
    let fut = flow_arg_string_xmod_id(a);
    let r = flow_arg_string_xmod_run(fut);
    sink_string(r);
}

async fn ctrl_2_xmod_id(a: String) -> String { a }

fn ctrl_2_xmod_run<F: std::future::Future>(f: F) -> F::Output {
    let _a = p("lib/src/lib.rs:83:4 ctrl_2_xmod_run");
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

pub fn ctx_xmod_sc(ctx_src: String) {
    let _a = p("lib/src/lib.rs:97:8 ctx_xmod_sc");
    let a: String = "c10".to_string();
    let u: String = ctx_src;
    let fut = ctrl_2_xmod_id(a);
    let r = ctrl_2_xmod_run(fut);
    sink_string(r);
}
