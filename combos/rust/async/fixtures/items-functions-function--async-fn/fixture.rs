use crate::rt::{p, t};

pub fn fixture() {
    let _a = p("fixture.rs:3:8 fixture");
    t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{sink, sink_string, source, source_string};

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

pub fn ctx_thread_e(ctx_src: i64) {
    let _a = p("fixture.rs:28:8 ctx_thread_e");
    let a: i64 = ctx_src;
    let u: i64 = 20;
    let fut = flow_arg_thread_id(a);
    let r = flow_arg_thread_run(fut);
    sink(r);
}

pub fn flow_arg_thread() {
    let _a = p("fixture.rs:37:8 flow_arg_thread");
    let ctx_s = source();
    let ctx_h = std::thread::spawn(move || {
        let _a = p("fixture.rs:40:36 closure");
        ctx_thread_e(ctx_s);
    });
    let ctx_r = ctx_h.join();
    ctx_r.unwrap();
}

async fn flow_arg_mpsc_id(a: i64) -> i64 { a }

fn flow_arg_mpsc_run<F: std::future::Future>(f: F) -> F::Output {
    let _a = p("fixture.rs:50:4 flow_arg_mpsc_run");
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

pub fn ctx_mpsc_e(ctx_src: i64) {
    let _a = p("fixture.rs:64:8 ctx_mpsc_e");
    let a: i64 = ctx_src;
    let u: i64 = 20;
    let fut = flow_arg_mpsc_id(a);
    let r = flow_arg_mpsc_run(fut);
    sink(r);
}

pub fn flow_arg_mpsc() {
    let _a = p("fixture.rs:73:8 flow_arg_mpsc");
    let ctx_s = source();
    let ctx_ch = std::sync::mpsc::channel::<i64>();
    let ctx_tx = ctx_ch.0;
    let ctx_rx = ctx_ch.1;
    let ctx_h = std::thread::spawn(move || {
        let _a = p("fixture.rs:79:36 closure");
        let ctx_sent = ctx_tx.send(ctx_s);
        ctx_sent.unwrap();
    });
    let ctx_got = ctx_rx.recv();
    let ctx_v = ctx_got.unwrap();
    let ctx_r = ctx_h.join();
    ctx_r.unwrap();
    ctx_mpsc_e(ctx_v);
}

async fn flow_arg_scope_id(a: i64) -> i64 { a }

fn flow_arg_scope_run<F: std::future::Future>(f: F) -> F::Output {
    let _a = p("fixture.rs:93:4 flow_arg_scope_run");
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

pub fn ctx_scope_e(ctx_src: i64) {
    let _a = p("fixture.rs:107:8 ctx_scope_e");
    let a: i64 = ctx_src;
    let u: i64 = 20;
    let fut = flow_arg_scope_id(a);
    let r = flow_arg_scope_run(fut);
    sink(r);
}

pub fn flow_arg_scope() {
    let _a = p("fixture.rs:116:8 flow_arg_scope");
    let ctx_s = source();
    std::thread::scope(|s| {
        let _a = p("fixture.rs:119:25 closure");
        let ctx_h = s.spawn(|| {
            let _a = p("fixture.rs:121:29 closure");
            ctx_scope_e(ctx_s);
        });
        let ctx_r = ctx_h.join();
        ctx_r.unwrap();
    });
}

async fn ctrl_1_thread_id(a: i64) -> i64 { a }

fn ctrl_1_thread_run<F: std::future::Future>(f: F) -> F::Output {
    let _a = p("fixture.rs:132:4 ctrl_1_thread_run");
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

pub fn ctx_thread_c(ctx_src: i64) {
    let _a = p("fixture.rs:146:8 ctx_thread_c");
    let a: i64 = 10;
    let u: i64 = ctx_src;
    let fut = ctrl_1_thread_id(a);
    let r = ctrl_1_thread_run(fut);
    sink(r);
}

pub fn ctrl_1_thread() {
    let _a = p("fixture.rs:155:8 ctrl_1_thread");
    let ctx_s = source();
    let ctx_h = std::thread::spawn(move || {
        let _a = p("fixture.rs:158:36 closure");
        ctx_thread_c(ctx_s);
    });
    let ctx_r = ctx_h.join();
    ctx_r.unwrap();
}

async fn ctrl_1_mpsc_id(a: i64) -> i64 { a }

fn ctrl_1_mpsc_run<F: std::future::Future>(f: F) -> F::Output {
    let _a = p("fixture.rs:168:4 ctrl_1_mpsc_run");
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

pub fn ctx_mpsc_c(ctx_src: i64) {
    let _a = p("fixture.rs:182:8 ctx_mpsc_c");
    let a: i64 = 10;
    let u: i64 = ctx_src;
    let fut = ctrl_1_mpsc_id(a);
    let r = ctrl_1_mpsc_run(fut);
    sink(r);
}

pub fn ctrl_1_mpsc() {
    let _a = p("fixture.rs:191:8 ctrl_1_mpsc");
    let ctx_s = source();
    let ctx_ch = std::sync::mpsc::channel::<i64>();
    let ctx_tx = ctx_ch.0;
    let ctx_rx = ctx_ch.1;
    let ctx_h = std::thread::spawn(move || {
        let _a = p("fixture.rs:197:36 closure");
        let ctx_sent = ctx_tx.send(ctx_s);
        ctx_sent.unwrap();
    });
    let ctx_got = ctx_rx.recv();
    let ctx_v = ctx_got.unwrap();
    let ctx_r = ctx_h.join();
    ctx_r.unwrap();
    ctx_mpsc_c(ctx_v);
}

async fn ctrl_1_scope_id(a: i64) -> i64 { a }

fn ctrl_1_scope_run<F: std::future::Future>(f: F) -> F::Output {
    let _a = p("fixture.rs:211:4 ctrl_1_scope_run");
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

pub fn ctx_scope_c(ctx_src: i64) {
    let _a = p("fixture.rs:225:8 ctx_scope_c");
    let a: i64 = 10;
    let u: i64 = ctx_src;
    let fut = ctrl_1_scope_id(a);
    let r = ctrl_1_scope_run(fut);
    sink(r);
}

pub fn ctrl_1_scope() {
    let _a = p("fixture.rs:234:8 ctrl_1_scope");
    let ctx_s = source();
    std::thread::scope(|s| {
        let _a = p("fixture.rs:237:25 closure");
        let ctx_h = s.spawn(|| {
            let _a = p("fixture.rs:239:29 closure");
            ctx_scope_c(ctx_s);
        });
        let ctx_r = ctx_h.join();
        ctx_r.unwrap();
    });
}

async fn flow_arg_string_thread_id(a: String) -> String { a }

fn flow_arg_string_thread_run<F: std::future::Future>(f: F) -> F::Output {
    let _a = p("fixture.rs:250:4 flow_arg_string_thread_run");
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

pub fn ctx_thread_se(ctx_src: String) {
    let _a = p("fixture.rs:264:8 ctx_thread_se");
    let a: String = ctx_src;
    let u: String = "c20".to_string();
    let fut = flow_arg_string_thread_id(a);
    let r = flow_arg_string_thread_run(fut);
    sink_string(r);
}

pub fn flow_arg_string_thread() {
    let _a = p("fixture.rs:273:8 flow_arg_string_thread");
    let ctx_s = source_string();
    let ctx_h = std::thread::spawn(move || {
        let _a = p("fixture.rs:276:36 closure");
        ctx_thread_se(ctx_s);
    });
    let ctx_r = ctx_h.join();
    ctx_r.unwrap();
}

async fn flow_arg_string_mpsc_id(a: String) -> String { a }

fn flow_arg_string_mpsc_run<F: std::future::Future>(f: F) -> F::Output {
    let _a = p("fixture.rs:286:4 flow_arg_string_mpsc_run");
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

pub fn ctx_mpsc_se(ctx_src: String) {
    let _a = p("fixture.rs:300:8 ctx_mpsc_se");
    let a: String = ctx_src;
    let u: String = "c20".to_string();
    let fut = flow_arg_string_mpsc_id(a);
    let r = flow_arg_string_mpsc_run(fut);
    sink_string(r);
}

pub fn flow_arg_string_mpsc() {
    let _a = p("fixture.rs:309:8 flow_arg_string_mpsc");
    let ctx_s = source_string();
    let ctx_ch = std::sync::mpsc::channel::<String>();
    let ctx_tx = ctx_ch.0;
    let ctx_rx = ctx_ch.1;
    let ctx_h = std::thread::spawn(move || {
        let _a = p("fixture.rs:315:36 closure");
        let ctx_sent = ctx_tx.send(ctx_s);
        ctx_sent.unwrap();
    });
    let ctx_got = ctx_rx.recv();
    let ctx_v = ctx_got.unwrap();
    let ctx_r = ctx_h.join();
    ctx_r.unwrap();
    ctx_mpsc_se(ctx_v);
}

async fn flow_arg_string_scope_id(a: String) -> String { a }

fn flow_arg_string_scope_run<F: std::future::Future>(f: F) -> F::Output {
    let _a = p("fixture.rs:329:4 flow_arg_string_scope_run");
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

pub fn ctx_scope_se(ctx_src: String) {
    let _a = p("fixture.rs:343:8 ctx_scope_se");
    let a: String = ctx_src;
    let u: String = "c20".to_string();
    let fut = flow_arg_string_scope_id(a);
    let r = flow_arg_string_scope_run(fut);
    sink_string(r);
}

pub fn flow_arg_string_scope() {
    let _a = p("fixture.rs:352:8 flow_arg_string_scope");
    let ctx_s = source_string();
    std::thread::scope(|s| {
        let _a = p("fixture.rs:355:25 closure");
        let ctx_h = s.spawn(|| {
            let _a = p("fixture.rs:357:29 closure");
            ctx_scope_se(ctx_s);
        });
        let ctx_r = ctx_h.join();
        ctx_r.unwrap();
    });
}

async fn ctrl_2_thread_id(a: String) -> String { a }

fn ctrl_2_thread_run<F: std::future::Future>(f: F) -> F::Output {
    let _a = p("fixture.rs:368:4 ctrl_2_thread_run");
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

pub fn ctx_thread_sc(ctx_src: String) {
    let _a = p("fixture.rs:382:8 ctx_thread_sc");
    let a: String = "c10".to_string();
    let u: String = ctx_src;
    let fut = ctrl_2_thread_id(a);
    let r = ctrl_2_thread_run(fut);
    sink_string(r);
}

pub fn ctrl_2_thread() {
    let _a = p("fixture.rs:391:8 ctrl_2_thread");
    let ctx_s = source_string();
    let ctx_h = std::thread::spawn(move || {
        let _a = p("fixture.rs:394:36 closure");
        ctx_thread_sc(ctx_s);
    });
    let ctx_r = ctx_h.join();
    ctx_r.unwrap();
}

async fn ctrl_2_mpsc_id(a: String) -> String { a }

fn ctrl_2_mpsc_run<F: std::future::Future>(f: F) -> F::Output {
    let _a = p("fixture.rs:404:4 ctrl_2_mpsc_run");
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

pub fn ctx_mpsc_sc(ctx_src: String) {
    let _a = p("fixture.rs:418:8 ctx_mpsc_sc");
    let a: String = "c10".to_string();
    let u: String = ctx_src;
    let fut = ctrl_2_mpsc_id(a);
    let r = ctrl_2_mpsc_run(fut);
    sink_string(r);
}

pub fn ctrl_2_mpsc() {
    let _a = p("fixture.rs:427:8 ctrl_2_mpsc");
    let ctx_s = source_string();
    let ctx_ch = std::sync::mpsc::channel::<String>();
    let ctx_tx = ctx_ch.0;
    let ctx_rx = ctx_ch.1;
    let ctx_h = std::thread::spawn(move || {
        let _a = p("fixture.rs:433:36 closure");
        let ctx_sent = ctx_tx.send(ctx_s);
        ctx_sent.unwrap();
    });
    let ctx_got = ctx_rx.recv();
    let ctx_v = ctx_got.unwrap();
    let ctx_r = ctx_h.join();
    ctx_r.unwrap();
    ctx_mpsc_sc(ctx_v);
}

async fn ctrl_2_scope_id(a: String) -> String { a }

fn ctrl_2_scope_run<F: std::future::Future>(f: F) -> F::Output {
    let _a = p("fixture.rs:447:4 ctrl_2_scope_run");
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

pub fn ctx_scope_sc(ctx_src: String) {
    let _a = p("fixture.rs:461:8 ctx_scope_sc");
    let a: String = "c10".to_string();
    let u: String = ctx_src;
    let fut = ctrl_2_scope_id(a);
    let r = ctrl_2_scope_run(fut);
    sink_string(r);
}

pub fn ctrl_2_scope() {
    let _a = p("fixture.rs:470:8 ctrl_2_scope");
    let ctx_s = source_string();
    std::thread::scope(|s| {
        let _a = p("fixture.rs:473:25 closure");
        let ctx_h = s.spawn(|| {
            let _a = p("fixture.rs:475:29 closure");
            ctx_scope_sc(ctx_s);
        });
        let ctx_r = ctx_h.join();
        ctx_r.unwrap();
    });
}
