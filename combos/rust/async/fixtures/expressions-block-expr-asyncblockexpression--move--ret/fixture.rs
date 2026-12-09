use crate::rt::{p, t};

pub fn fixture() {
    let _a = p("fixture.rs:3:8 fixture");
    t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{sink, source};

fn flow_move_capture_thread_block_on<F: std::future::Future>(fut: F) -> F::Output {
    let _a = p("fixture.rs:12:4 flow_move_capture_thread_block_on");
    let mut pinned = Box::pin(fut);
    let mut cx = std::task::Context::from_waker(std::task::Waker::noop());
    loop {
        if let std::task::Poll::Ready(v) = std::future::Future::poll(pinned.as_mut(), &mut cx) {
            return v;
        }
    }
}

pub fn ctx_thread_e(ctx_src: i64) -> i64 {
    let _a = p("fixture.rs:23:8 ctx_thread_e");
    let mut x: i64 = ctx_src;
    let w: i64 = 20;
    let fut = async move { x.clone() };
    x = w;
    let kept = x;
    let r = flow_move_capture_thread_block_on(fut);
    r
}

pub fn flow_move_capture_thread() {
    let _a = p("fixture.rs:34:8 flow_move_capture_thread");
    let ctx_s = source();
    let ctx_h = std::thread::spawn(move || -> i64 {
        let _a = p("fixture.rs:37:36 closure");
        ctx_thread_e(ctx_s)
    });
    let ctx_j = ctx_h.join();
    let ctx_r = ctx_j.unwrap();
    sink(ctx_r);
}

fn flow_move_capture_mpsc_block_on<F: std::future::Future>(fut: F) -> F::Output {
    let _a = p("fixture.rs:46:4 flow_move_capture_mpsc_block_on");
    let mut pinned = Box::pin(fut);
    let mut cx = std::task::Context::from_waker(std::task::Waker::noop());
    loop {
        if let std::task::Poll::Ready(v) = std::future::Future::poll(pinned.as_mut(), &mut cx) {
            return v;
        }
    }
}

pub fn ctx_mpsc_e(ctx_src: i64) -> i64 {
    let _a = p("fixture.rs:57:8 ctx_mpsc_e");
    let mut x: i64 = ctx_src;
    let w: i64 = 20;
    let fut = async move { x.clone() };
    x = w;
    let kept = x;
    let r = flow_move_capture_mpsc_block_on(fut);
    r
}

pub fn flow_move_capture_mpsc() {
    let _a = p("fixture.rs:68:8 flow_move_capture_mpsc");
    let ctx_s = source();
    let ctx_ch = std::sync::mpsc::channel::<i64>();
    let ctx_tx = ctx_ch.0;
    let ctx_rx = ctx_ch.1;
    let ctx_h = std::thread::spawn(move || {
        let _a = p("fixture.rs:74:36 closure");
        let ctx_v = ctx_mpsc_e(ctx_s);
        let ctx_sent = ctx_tx.send(ctx_v);
        ctx_sent.unwrap();
    });
    let ctx_got = ctx_rx.recv();
    let ctx_r = ctx_got.unwrap();
    let ctx_j = ctx_h.join();
    ctx_j.unwrap();
    sink(ctx_r);
}

fn flow_move_capture_scope_block_on<F: std::future::Future>(fut: F) -> F::Output {
    let _a = p("fixture.rs:87:4 flow_move_capture_scope_block_on");
    let mut pinned = Box::pin(fut);
    let mut cx = std::task::Context::from_waker(std::task::Waker::noop());
    loop {
        if let std::task::Poll::Ready(v) = std::future::Future::poll(pinned.as_mut(), &mut cx) {
            return v;
        }
    }
}

pub fn ctx_scope_e(ctx_src: i64) -> i64 {
    let _a = p("fixture.rs:98:8 ctx_scope_e");
    let mut x: i64 = ctx_src;
    let w: i64 = 20;
    let fut = async move { x.clone() };
    x = w;
    let kept = x;
    let r = flow_move_capture_scope_block_on(fut);
    r
}

pub fn flow_move_capture_scope() {
    let _a = p("fixture.rs:109:8 flow_move_capture_scope");
    let ctx_s = source();
    let ctx_r = std::thread::scope(|s| -> i64 {
        let _a = p("fixture.rs:112:37 closure");
        let ctx_h = s.spawn(|| -> i64 {
            let _a = p("fixture.rs:114:29 closure");
            ctx_scope_e(ctx_s)
        });
        let ctx_j = ctx_h.join();
        ctx_j.unwrap()
    });
    sink(ctx_r);
}

fn ctrl_1_thread_block_on<F: std::future::Future>(fut: F) -> F::Output {
    let _a = p("fixture.rs:124:4 ctrl_1_thread_block_on");
    let mut pinned = Box::pin(fut);
    let mut cx = std::task::Context::from_waker(std::task::Waker::noop());
    loop {
        if let std::task::Poll::Ready(v) = std::future::Future::poll(pinned.as_mut(), &mut cx) {
            return v;
        }
    }
}

pub fn ctx_thread_c(ctx_src: i64) -> i64 {
    let _a = p("fixture.rs:135:8 ctx_thread_c");
    let mut x: i64 = 10;
    let w: i64 = ctx_src;
    let fut = async move { x.clone() };
    x = w;
    let kept = x;
    let r = ctrl_1_thread_block_on(fut);
    r
}

pub fn ctrl_1_thread() {
    let _a = p("fixture.rs:146:8 ctrl_1_thread");
    let ctx_s = source();
    let ctx_h = std::thread::spawn(move || -> i64 {
        let _a = p("fixture.rs:149:36 closure");
        ctx_thread_c(ctx_s)
    });
    let ctx_j = ctx_h.join();
    let ctx_r = ctx_j.unwrap();
    sink(ctx_r);
}

fn ctrl_1_mpsc_block_on<F: std::future::Future>(fut: F) -> F::Output {
    let _a = p("fixture.rs:158:4 ctrl_1_mpsc_block_on");
    let mut pinned = Box::pin(fut);
    let mut cx = std::task::Context::from_waker(std::task::Waker::noop());
    loop {
        if let std::task::Poll::Ready(v) = std::future::Future::poll(pinned.as_mut(), &mut cx) {
            return v;
        }
    }
}

pub fn ctx_mpsc_c(ctx_src: i64) -> i64 {
    let _a = p("fixture.rs:169:8 ctx_mpsc_c");
    let mut x: i64 = 10;
    let w: i64 = ctx_src;
    let fut = async move { x.clone() };
    x = w;
    let kept = x;
    let r = ctrl_1_mpsc_block_on(fut);
    r
}

pub fn ctrl_1_mpsc() {
    let _a = p("fixture.rs:180:8 ctrl_1_mpsc");
    let ctx_s = source();
    let ctx_ch = std::sync::mpsc::channel::<i64>();
    let ctx_tx = ctx_ch.0;
    let ctx_rx = ctx_ch.1;
    let ctx_h = std::thread::spawn(move || {
        let _a = p("fixture.rs:186:36 closure");
        let ctx_v = ctx_mpsc_c(ctx_s);
        let ctx_sent = ctx_tx.send(ctx_v);
        ctx_sent.unwrap();
    });
    let ctx_got = ctx_rx.recv();
    let ctx_r = ctx_got.unwrap();
    let ctx_j = ctx_h.join();
    ctx_j.unwrap();
    sink(ctx_r);
}

fn ctrl_1_scope_block_on<F: std::future::Future>(fut: F) -> F::Output {
    let _a = p("fixture.rs:199:4 ctrl_1_scope_block_on");
    let mut pinned = Box::pin(fut);
    let mut cx = std::task::Context::from_waker(std::task::Waker::noop());
    loop {
        if let std::task::Poll::Ready(v) = std::future::Future::poll(pinned.as_mut(), &mut cx) {
            return v;
        }
    }
}

pub fn ctx_scope_c(ctx_src: i64) -> i64 {
    let _a = p("fixture.rs:210:8 ctx_scope_c");
    let mut x: i64 = 10;
    let w: i64 = ctx_src;
    let fut = async move { x.clone() };
    x = w;
    let kept = x;
    let r = ctrl_1_scope_block_on(fut);
    r
}

pub fn ctrl_1_scope() {
    let _a = p("fixture.rs:221:8 ctrl_1_scope");
    let ctx_s = source();
    let ctx_r = std::thread::scope(|s| -> i64 {
        let _a = p("fixture.rs:224:37 closure");
        let ctx_h = s.spawn(|| -> i64 {
            let _a = p("fixture.rs:226:29 closure");
            ctx_scope_c(ctx_s)
        });
        let ctx_j = ctx_h.join();
        ctx_j.unwrap()
    });
    sink(ctx_r);
}
