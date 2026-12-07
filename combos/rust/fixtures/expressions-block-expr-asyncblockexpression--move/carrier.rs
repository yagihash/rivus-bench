use crate::rt::{p, sink};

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
