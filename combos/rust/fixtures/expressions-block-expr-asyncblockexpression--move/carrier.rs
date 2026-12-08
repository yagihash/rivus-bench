use crate::rt::{p, sink, sink_string};

fn flow_move_capture_file_block_on<F: std::future::Future>(fut: F) -> F::Output {
    let _a = p("carrier.rs:3:4 flow_move_capture_file_block_on");
    let mut pinned = Box::pin(fut);
    let mut cx = std::task::Context::from_waker(std::task::Waker::noop());
    loop {
        if let std::task::Poll::Ready(v) = std::future::Future::poll(pinned.as_mut(), &mut cx) {
            return v;
        }
    }
}

pub fn ctx_file_e(ctx_src: i64) {
    let _a = p("carrier.rs:14:8 ctx_file_e");
    let mut x: i64 = ctx_src;
    let w: i64 = 20;
    let fut = async move { x.clone() };
    x = w;
    let kept = x;
    let r = flow_move_capture_file_block_on(fut);
    sink(r);
}

fn ctrl_1_file_block_on<F: std::future::Future>(fut: F) -> F::Output {
    let _a = p("carrier.rs:25:4 ctrl_1_file_block_on");
    let mut pinned = Box::pin(fut);
    let mut cx = std::task::Context::from_waker(std::task::Waker::noop());
    loop {
        if let std::task::Poll::Ready(v) = std::future::Future::poll(pinned.as_mut(), &mut cx) {
            return v;
        }
    }
}

pub fn ctx_file_c(ctx_src: i64) {
    let _a = p("carrier.rs:36:8 ctx_file_c");
    let mut x: i64 = 10;
    let w: i64 = ctx_src;
    let fut = async move { x.clone() };
    x = w;
    let kept = x;
    let r = ctrl_1_file_block_on(fut);
    sink(r);
}

fn flow_move_capture_string_file_block_on<F: std::future::Future>(fut: F) -> F::Output {
    let _a = p("carrier.rs:47:4 flow_move_capture_string_file_block_on");
    let mut pinned = Box::pin(fut);
    let mut cx = std::task::Context::from_waker(std::task::Waker::noop());
    loop {
        if let std::task::Poll::Ready(v) = std::future::Future::poll(pinned.as_mut(), &mut cx) {
            return v;
        }
    }
}

pub fn ctx_file_se(ctx_src: String) {
    let _a = p("carrier.rs:58:8 ctx_file_se");
    let mut x: String = ctx_src;
    let w: String = "c20".to_string();
    let fut = async move { x.clone() };
    x = w;
    let kept = x;
    let r = flow_move_capture_string_file_block_on(fut);
    sink_string(r);
}

fn ctrl_2_file_block_on<F: std::future::Future>(fut: F) -> F::Output {
    let _a = p("carrier.rs:69:4 ctrl_2_file_block_on");
    let mut pinned = Box::pin(fut);
    let mut cx = std::task::Context::from_waker(std::task::Waker::noop());
    loop {
        if let std::task::Poll::Ready(v) = std::future::Future::poll(pinned.as_mut(), &mut cx) {
            return v;
        }
    }
}

pub fn ctx_file_sc(ctx_src: String) {
    let _a = p("carrier.rs:80:8 ctx_file_sc");
    let mut x: String = "c10".to_string();
    let w: String = ctx_src;
    let fut = async move { x.clone() };
    x = w;
    let kept = x;
    let r = ctrl_2_file_block_on(fut);
    sink_string(r);
}
