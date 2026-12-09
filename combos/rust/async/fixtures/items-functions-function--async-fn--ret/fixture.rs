use crate::rt::{p, t};

pub fn fixture() {
    let _a = p("fixture.rs:3:8 fixture");
    t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{sink, source};

async fn flow_arg_thread_id(a: i64) -> i64 { a }

fn flow_arg_thread_run<F: std::future::Future>(f: F) -> F::Output {
    let _a = p("fixture.rs:14:4 flow_arg_thread_run");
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

pub fn ctx_thread_e(ctx_src: i64) -> i64 {
    let _a = p("fixture.rs:28:8 ctx_thread_e");
    let a: i64 = ctx_src;
    let u: i64 = 20;
    let fut = flow_arg_thread_id(a);
    let r = flow_arg_thread_run(fut);
    r
}

pub fn flow_arg_thread() {
    let _a = p("fixture.rs:37:8 flow_arg_thread");
    let ctx_s = source();
    let ctx_h = std::thread::spawn(move || -> i64 {
        let _a = p("fixture.rs:40:36 closure");
        ctx_thread_e(ctx_s)
    });
    let ctx_j = ctx_h.join();
    let ctx_r = ctx_j.unwrap();
    sink(ctx_r);
}

async fn flow_arg_mpsc_id(a: i64) -> i64 { a }

fn flow_arg_mpsc_run<F: std::future::Future>(f: F) -> F::Output {
    let _a = p("fixture.rs:51:4 flow_arg_mpsc_run");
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

pub fn ctx_mpsc_e(ctx_src: i64) -> i64 {
    let _a = p("fixture.rs:65:8 ctx_mpsc_e");
    let a: i64 = ctx_src;
    let u: i64 = 20;
    let fut = flow_arg_mpsc_id(a);
    let r = flow_arg_mpsc_run(fut);
    r
}

pub fn flow_arg_mpsc() {
    let _a = p("fixture.rs:74:8 flow_arg_mpsc");
    let ctx_s = source();
    let ctx_ch = std::sync::mpsc::channel::<i64>();
    let ctx_tx = ctx_ch.0;
    let ctx_rx = ctx_ch.1;
    let ctx_h = std::thread::spawn(move || {
        let _a = p("fixture.rs:80:36 closure");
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

async fn flow_arg_scope_id(a: i64) -> i64 { a }

fn flow_arg_scope_run<F: std::future::Future>(f: F) -> F::Output {
    let _a = p("fixture.rs:95:4 flow_arg_scope_run");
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

pub fn ctx_scope_e(ctx_src: i64) -> i64 {
    let _a = p("fixture.rs:109:8 ctx_scope_e");
    let a: i64 = ctx_src;
    let u: i64 = 20;
    let fut = flow_arg_scope_id(a);
    let r = flow_arg_scope_run(fut);
    r
}

pub fn flow_arg_scope() {
    let _a = p("fixture.rs:118:8 flow_arg_scope");
    let ctx_s = source();
    let ctx_r = std::thread::scope(|s| -> i64 {
        let _a = p("fixture.rs:121:37 closure");
        let ctx_h = s.spawn(|| -> i64 {
            let _a = p("fixture.rs:123:29 closure");
            ctx_scope_e(ctx_s)
        });
        let ctx_j = ctx_h.join();
        ctx_j.unwrap()
    });
    sink(ctx_r);
}

async fn ctrl_1_thread_id(a: i64) -> i64 { a }

fn ctrl_1_thread_run<F: std::future::Future>(f: F) -> F::Output {
    let _a = p("fixture.rs:135:4 ctrl_1_thread_run");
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

pub fn ctx_thread_c(ctx_src: i64) -> i64 {
    let _a = p("fixture.rs:149:8 ctx_thread_c");
    let a: i64 = 10;
    let u: i64 = ctx_src;
    let fut = ctrl_1_thread_id(a);
    let r = ctrl_1_thread_run(fut);
    r
}

pub fn ctrl_1_thread() {
    let _a = p("fixture.rs:158:8 ctrl_1_thread");
    let ctx_s = source();
    let ctx_h = std::thread::spawn(move || -> i64 {
        let _a = p("fixture.rs:161:36 closure");
        ctx_thread_c(ctx_s)
    });
    let ctx_j = ctx_h.join();
    let ctx_r = ctx_j.unwrap();
    sink(ctx_r);
}

async fn ctrl_1_mpsc_id(a: i64) -> i64 { a }

fn ctrl_1_mpsc_run<F: std::future::Future>(f: F) -> F::Output {
    let _a = p("fixture.rs:172:4 ctrl_1_mpsc_run");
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

pub fn ctx_mpsc_c(ctx_src: i64) -> i64 {
    let _a = p("fixture.rs:186:8 ctx_mpsc_c");
    let a: i64 = 10;
    let u: i64 = ctx_src;
    let fut = ctrl_1_mpsc_id(a);
    let r = ctrl_1_mpsc_run(fut);
    r
}

pub fn ctrl_1_mpsc() {
    let _a = p("fixture.rs:195:8 ctrl_1_mpsc");
    let ctx_s = source();
    let ctx_ch = std::sync::mpsc::channel::<i64>();
    let ctx_tx = ctx_ch.0;
    let ctx_rx = ctx_ch.1;
    let ctx_h = std::thread::spawn(move || {
        let _a = p("fixture.rs:201:36 closure");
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

async fn ctrl_1_scope_id(a: i64) -> i64 { a }

fn ctrl_1_scope_run<F: std::future::Future>(f: F) -> F::Output {
    let _a = p("fixture.rs:216:4 ctrl_1_scope_run");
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

pub fn ctx_scope_c(ctx_src: i64) -> i64 {
    let _a = p("fixture.rs:230:8 ctx_scope_c");
    let a: i64 = 10;
    let u: i64 = ctx_src;
    let fut = ctrl_1_scope_id(a);
    let r = ctrl_1_scope_run(fut);
    r
}

pub fn ctrl_1_scope() {
    let _a = p("fixture.rs:239:8 ctrl_1_scope");
    let ctx_s = source();
    let ctx_r = std::thread::scope(|s| -> i64 {
        let _a = p("fixture.rs:242:37 closure");
        let ctx_h = s.spawn(|| -> i64 {
            let _a = p("fixture.rs:244:29 closure");
            ctx_scope_c(ctx_s)
        });
        let ctx_j = ctx_h.join();
        ctx_j.unwrap()
    });
    sink(ctx_r);
}
