use crate::rt::{p, sink};

async fn flow_arg_file_id(a: i64) -> i64 { a }

fn flow_arg_file_run<F: std::future::Future>(f: F) -> F::Output {
    let _a = p("carrier.rs:5:4 flow_arg_file_run");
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

pub fn ctx_file_e(ctx_src: i64) {
    let _a = p("carrier.rs:19:8 ctx_file_e");
    let a: i64 = ctx_src;
    let u: i64 = 20;
    let fut = flow_arg_file_id(a);
    let r = flow_arg_file_run(fut);
    sink(r);
}

async fn ctrl_1_file_id(a: i64) -> i64 { a }

fn ctrl_1_file_run<F: std::future::Future>(f: F) -> F::Output {
    let _a = p("carrier.rs:30:4 ctrl_1_file_run");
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

pub fn ctx_file_c(ctx_src: i64) {
    let _a = p("carrier.rs:44:8 ctx_file_c");
    let a: i64 = 10;
    let u: i64 = ctx_src;
    let fut = ctrl_1_file_id(a);
    let r = ctrl_1_file_run(fut);
    sink(r);
}
