use crate::rt::{p, sink, sink_string};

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

async fn flow_arg_string_file_id(a: String) -> String { a }

fn flow_arg_string_file_run<F: std::future::Future>(f: F) -> F::Output {
    let _a = p("carrier.rs:55:4 flow_arg_string_file_run");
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

pub fn ctx_file_se(ctx_src: String) {
    let _a = p("carrier.rs:69:8 ctx_file_se");
    let a: String = ctx_src;
    let u: String = "c20".to_string();
    let fut = flow_arg_string_file_id(a);
    let r = flow_arg_string_file_run(fut);
    sink_string(r);
}

async fn ctrl_2_file_id(a: String) -> String { a }

fn ctrl_2_file_run<F: std::future::Future>(f: F) -> F::Output {
    let _a = p("carrier.rs:80:4 ctrl_2_file_run");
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

pub fn ctx_file_sc(ctx_src: String) {
    let _a = p("carrier.rs:94:8 ctx_file_sc");
    let a: String = "c10".to_string();
    let u: String = ctx_src;
    let fut = ctrl_2_file_id(a);
    let r = ctrl_2_file_run(fut);
    sink_string(r);
}
