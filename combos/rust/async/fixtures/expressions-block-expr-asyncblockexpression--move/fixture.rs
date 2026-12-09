use crate::rt::{p, t};

pub fn fixture() {
    let _a = p("fixture.rs:3:8 fixture");
    t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{sink, sink_string, source, source_string};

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

pub fn ctx_thread_e(ctx_src: i64) {
    let _a = p("fixture.rs:23:8 ctx_thread_e");
    let mut x: i64 = ctx_src;
    let w: i64 = 20;
    let fut = async move { x.clone() };
    x = w;
    let kept = x;
    let r = flow_move_capture_thread_block_on(fut);
    sink(r);
}

pub fn flow_move_capture_thread() {
    let _a = p("fixture.rs:34:8 flow_move_capture_thread");
    let ctx_s = source();
    let ctx_h = std::thread::spawn(move || {
        let _a = p("fixture.rs:37:36 closure");
        ctx_thread_e(ctx_s);
    });
    let ctx_r = ctx_h.join();
    ctx_r.unwrap();
}

fn flow_move_capture_mpsc_block_on<F: std::future::Future>(fut: F) -> F::Output {
    let _a = p("fixture.rs:45:4 flow_move_capture_mpsc_block_on");
    let mut pinned = Box::pin(fut);
    let mut cx = std::task::Context::from_waker(std::task::Waker::noop());
    loop {
        if let std::task::Poll::Ready(v) = std::future::Future::poll(pinned.as_mut(), &mut cx) {
            return v;
        }
    }
}

pub fn ctx_mpsc_e(ctx_src: i64) {
    let _a = p("fixture.rs:56:8 ctx_mpsc_e");
    let mut x: i64 = ctx_src;
    let w: i64 = 20;
    let fut = async move { x.clone() };
    x = w;
    let kept = x;
    let r = flow_move_capture_mpsc_block_on(fut);
    sink(r);
}

pub fn flow_move_capture_mpsc() {
    let _a = p("fixture.rs:67:8 flow_move_capture_mpsc");
    let ctx_s = source();
    let ctx_ch = std::sync::mpsc::channel::<i64>();
    let ctx_tx = ctx_ch.0;
    let ctx_rx = ctx_ch.1;
    let ctx_h = std::thread::spawn(move || {
        let _a = p("fixture.rs:73:36 closure");
        let ctx_sent = ctx_tx.send(ctx_s);
        ctx_sent.unwrap();
    });
    let ctx_got = ctx_rx.recv();
    let ctx_v = ctx_got.unwrap();
    let ctx_r = ctx_h.join();
    ctx_r.unwrap();
    ctx_mpsc_e(ctx_v);
}

fn flow_move_capture_scope_block_on<F: std::future::Future>(fut: F) -> F::Output {
    let _a = p("fixture.rs:85:4 flow_move_capture_scope_block_on");
    let mut pinned = Box::pin(fut);
    let mut cx = std::task::Context::from_waker(std::task::Waker::noop());
    loop {
        if let std::task::Poll::Ready(v) = std::future::Future::poll(pinned.as_mut(), &mut cx) {
            return v;
        }
    }
}

pub fn ctx_scope_e(ctx_src: i64) {
    let _a = p("fixture.rs:96:8 ctx_scope_e");
    let mut x: i64 = ctx_src;
    let w: i64 = 20;
    let fut = async move { x.clone() };
    x = w;
    let kept = x;
    let r = flow_move_capture_scope_block_on(fut);
    sink(r);
}

pub fn flow_move_capture_scope() {
    let _a = p("fixture.rs:107:8 flow_move_capture_scope");
    let ctx_s = source();
    std::thread::scope(|s| {
        let _a = p("fixture.rs:110:25 closure");
        let ctx_h = s.spawn(|| {
            let _a = p("fixture.rs:112:29 closure");
            ctx_scope_e(ctx_s);
        });
        let ctx_r = ctx_h.join();
        ctx_r.unwrap();
    });
}

fn ctrl_1_thread_block_on<F: std::future::Future>(fut: F) -> F::Output {
    let _a = p("fixture.rs:121:4 ctrl_1_thread_block_on");
    let mut pinned = Box::pin(fut);
    let mut cx = std::task::Context::from_waker(std::task::Waker::noop());
    loop {
        if let std::task::Poll::Ready(v) = std::future::Future::poll(pinned.as_mut(), &mut cx) {
            return v;
        }
    }
}

pub fn ctx_thread_c(ctx_src: i64) {
    let _a = p("fixture.rs:132:8 ctx_thread_c");
    let mut x: i64 = 10;
    let w: i64 = ctx_src;
    let fut = async move { x.clone() };
    x = w;
    let kept = x;
    let r = ctrl_1_thread_block_on(fut);
    sink(r);
}

pub fn ctrl_1_thread() {
    let _a = p("fixture.rs:143:8 ctrl_1_thread");
    let ctx_s = source();
    let ctx_h = std::thread::spawn(move || {
        let _a = p("fixture.rs:146:36 closure");
        ctx_thread_c(ctx_s);
    });
    let ctx_r = ctx_h.join();
    ctx_r.unwrap();
}

fn ctrl_1_mpsc_block_on<F: std::future::Future>(fut: F) -> F::Output {
    let _a = p("fixture.rs:154:4 ctrl_1_mpsc_block_on");
    let mut pinned = Box::pin(fut);
    let mut cx = std::task::Context::from_waker(std::task::Waker::noop());
    loop {
        if let std::task::Poll::Ready(v) = std::future::Future::poll(pinned.as_mut(), &mut cx) {
            return v;
        }
    }
}

pub fn ctx_mpsc_c(ctx_src: i64) {
    let _a = p("fixture.rs:165:8 ctx_mpsc_c");
    let mut x: i64 = 10;
    let w: i64 = ctx_src;
    let fut = async move { x.clone() };
    x = w;
    let kept = x;
    let r = ctrl_1_mpsc_block_on(fut);
    sink(r);
}

pub fn ctrl_1_mpsc() {
    let _a = p("fixture.rs:176:8 ctrl_1_mpsc");
    let ctx_s = source();
    let ctx_ch = std::sync::mpsc::channel::<i64>();
    let ctx_tx = ctx_ch.0;
    let ctx_rx = ctx_ch.1;
    let ctx_h = std::thread::spawn(move || {
        let _a = p("fixture.rs:182:36 closure");
        let ctx_sent = ctx_tx.send(ctx_s);
        ctx_sent.unwrap();
    });
    let ctx_got = ctx_rx.recv();
    let ctx_v = ctx_got.unwrap();
    let ctx_r = ctx_h.join();
    ctx_r.unwrap();
    ctx_mpsc_c(ctx_v);
}

fn ctrl_1_scope_block_on<F: std::future::Future>(fut: F) -> F::Output {
    let _a = p("fixture.rs:194:4 ctrl_1_scope_block_on");
    let mut pinned = Box::pin(fut);
    let mut cx = std::task::Context::from_waker(std::task::Waker::noop());
    loop {
        if let std::task::Poll::Ready(v) = std::future::Future::poll(pinned.as_mut(), &mut cx) {
            return v;
        }
    }
}

pub fn ctx_scope_c(ctx_src: i64) {
    let _a = p("fixture.rs:205:8 ctx_scope_c");
    let mut x: i64 = 10;
    let w: i64 = ctx_src;
    let fut = async move { x.clone() };
    x = w;
    let kept = x;
    let r = ctrl_1_scope_block_on(fut);
    sink(r);
}

pub fn ctrl_1_scope() {
    let _a = p("fixture.rs:216:8 ctrl_1_scope");
    let ctx_s = source();
    std::thread::scope(|s| {
        let _a = p("fixture.rs:219:25 closure");
        let ctx_h = s.spawn(|| {
            let _a = p("fixture.rs:221:29 closure");
            ctx_scope_c(ctx_s);
        });
        let ctx_r = ctx_h.join();
        ctx_r.unwrap();
    });
}

fn flow_move_capture_string_thread_block_on<F: std::future::Future>(fut: F) -> F::Output {
    let _a = p("fixture.rs:230:4 flow_move_capture_string_thread_block_on");
    let mut pinned = Box::pin(fut);
    let mut cx = std::task::Context::from_waker(std::task::Waker::noop());
    loop {
        if let std::task::Poll::Ready(v) = std::future::Future::poll(pinned.as_mut(), &mut cx) {
            return v;
        }
    }
}

pub fn ctx_thread_se(ctx_src: String) {
    let _a = p("fixture.rs:241:8 ctx_thread_se");
    let mut x: String = ctx_src;
    let w: String = "c20".to_string();
    let fut = async move { x.clone() };
    x = w;
    let kept = x;
    let r = flow_move_capture_string_thread_block_on(fut);
    sink_string(r);
}

pub fn flow_move_capture_string_thread() {
    let _a = p("fixture.rs:252:8 flow_move_capture_string_thread");
    let ctx_s = source_string();
    let ctx_h = std::thread::spawn(move || {
        let _a = p("fixture.rs:255:36 closure");
        ctx_thread_se(ctx_s);
    });
    let ctx_r = ctx_h.join();
    ctx_r.unwrap();
}

fn flow_move_capture_string_mpsc_block_on<F: std::future::Future>(fut: F) -> F::Output {
    let _a = p("fixture.rs:263:4 flow_move_capture_string_mpsc_block_on");
    let mut pinned = Box::pin(fut);
    let mut cx = std::task::Context::from_waker(std::task::Waker::noop());
    loop {
        if let std::task::Poll::Ready(v) = std::future::Future::poll(pinned.as_mut(), &mut cx) {
            return v;
        }
    }
}

pub fn ctx_mpsc_se(ctx_src: String) {
    let _a = p("fixture.rs:274:8 ctx_mpsc_se");
    let mut x: String = ctx_src;
    let w: String = "c20".to_string();
    let fut = async move { x.clone() };
    x = w;
    let kept = x;
    let r = flow_move_capture_string_mpsc_block_on(fut);
    sink_string(r);
}

pub fn flow_move_capture_string_mpsc() {
    let _a = p("fixture.rs:285:8 flow_move_capture_string_mpsc");
    let ctx_s = source_string();
    let ctx_ch = std::sync::mpsc::channel::<String>();
    let ctx_tx = ctx_ch.0;
    let ctx_rx = ctx_ch.1;
    let ctx_h = std::thread::spawn(move || {
        let _a = p("fixture.rs:291:36 closure");
        let ctx_sent = ctx_tx.send(ctx_s);
        ctx_sent.unwrap();
    });
    let ctx_got = ctx_rx.recv();
    let ctx_v = ctx_got.unwrap();
    let ctx_r = ctx_h.join();
    ctx_r.unwrap();
    ctx_mpsc_se(ctx_v);
}

fn flow_move_capture_string_scope_block_on<F: std::future::Future>(fut: F) -> F::Output {
    let _a = p("fixture.rs:303:4 flow_move_capture_string_scope_block_on");
    let mut pinned = Box::pin(fut);
    let mut cx = std::task::Context::from_waker(std::task::Waker::noop());
    loop {
        if let std::task::Poll::Ready(v) = std::future::Future::poll(pinned.as_mut(), &mut cx) {
            return v;
        }
    }
}

pub fn ctx_scope_se(ctx_src: String) {
    let _a = p("fixture.rs:314:8 ctx_scope_se");
    let mut x: String = ctx_src;
    let w: String = "c20".to_string();
    let fut = async move { x.clone() };
    x = w;
    let kept = x;
    let r = flow_move_capture_string_scope_block_on(fut);
    sink_string(r);
}

pub fn flow_move_capture_string_scope() {
    let _a = p("fixture.rs:325:8 flow_move_capture_string_scope");
    let ctx_s = source_string();
    std::thread::scope(|s| {
        let _a = p("fixture.rs:328:25 closure");
        let ctx_h = s.spawn(|| {
            let _a = p("fixture.rs:330:29 closure");
            ctx_scope_se(ctx_s);
        });
        let ctx_r = ctx_h.join();
        ctx_r.unwrap();
    });
}

fn ctrl_2_thread_block_on<F: std::future::Future>(fut: F) -> F::Output {
    let _a = p("fixture.rs:339:4 ctrl_2_thread_block_on");
    let mut pinned = Box::pin(fut);
    let mut cx = std::task::Context::from_waker(std::task::Waker::noop());
    loop {
        if let std::task::Poll::Ready(v) = std::future::Future::poll(pinned.as_mut(), &mut cx) {
            return v;
        }
    }
}

pub fn ctx_thread_sc(ctx_src: String) {
    let _a = p("fixture.rs:350:8 ctx_thread_sc");
    let mut x: String = "c10".to_string();
    let w: String = ctx_src;
    let fut = async move { x.clone() };
    x = w;
    let kept = x;
    let r = ctrl_2_thread_block_on(fut);
    sink_string(r);
}

pub fn ctrl_2_thread() {
    let _a = p("fixture.rs:361:8 ctrl_2_thread");
    let ctx_s = source_string();
    let ctx_h = std::thread::spawn(move || {
        let _a = p("fixture.rs:364:36 closure");
        ctx_thread_sc(ctx_s);
    });
    let ctx_r = ctx_h.join();
    ctx_r.unwrap();
}

fn ctrl_2_mpsc_block_on<F: std::future::Future>(fut: F) -> F::Output {
    let _a = p("fixture.rs:372:4 ctrl_2_mpsc_block_on");
    let mut pinned = Box::pin(fut);
    let mut cx = std::task::Context::from_waker(std::task::Waker::noop());
    loop {
        if let std::task::Poll::Ready(v) = std::future::Future::poll(pinned.as_mut(), &mut cx) {
            return v;
        }
    }
}

pub fn ctx_mpsc_sc(ctx_src: String) {
    let _a = p("fixture.rs:383:8 ctx_mpsc_sc");
    let mut x: String = "c10".to_string();
    let w: String = ctx_src;
    let fut = async move { x.clone() };
    x = w;
    let kept = x;
    let r = ctrl_2_mpsc_block_on(fut);
    sink_string(r);
}

pub fn ctrl_2_mpsc() {
    let _a = p("fixture.rs:394:8 ctrl_2_mpsc");
    let ctx_s = source_string();
    let ctx_ch = std::sync::mpsc::channel::<String>();
    let ctx_tx = ctx_ch.0;
    let ctx_rx = ctx_ch.1;
    let ctx_h = std::thread::spawn(move || {
        let _a = p("fixture.rs:400:36 closure");
        let ctx_sent = ctx_tx.send(ctx_s);
        ctx_sent.unwrap();
    });
    let ctx_got = ctx_rx.recv();
    let ctx_v = ctx_got.unwrap();
    let ctx_r = ctx_h.join();
    ctx_r.unwrap();
    ctx_mpsc_sc(ctx_v);
}

fn ctrl_2_scope_block_on<F: std::future::Future>(fut: F) -> F::Output {
    let _a = p("fixture.rs:412:4 ctrl_2_scope_block_on");
    let mut pinned = Box::pin(fut);
    let mut cx = std::task::Context::from_waker(std::task::Waker::noop());
    loop {
        if let std::task::Poll::Ready(v) = std::future::Future::poll(pinned.as_mut(), &mut cx) {
            return v;
        }
    }
}

pub fn ctx_scope_sc(ctx_src: String) {
    let _a = p("fixture.rs:423:8 ctx_scope_sc");
    let mut x: String = "c10".to_string();
    let w: String = ctx_src;
    let fut = async move { x.clone() };
    x = w;
    let kept = x;
    let r = ctrl_2_scope_block_on(fut);
    sink_string(r);
}

pub fn ctrl_2_scope() {
    let _a = p("fixture.rs:434:8 ctrl_2_scope");
    let ctx_s = source_string();
    std::thread::scope(|s| {
        let _a = p("fixture.rs:437:25 closure");
        let ctx_h = s.spawn(|| {
            let _a = p("fixture.rs:439:29 closure");
            ctx_scope_sc(ctx_s);
        });
        let ctx_r = ctx_h.join();
        ctx_r.unwrap();
    });
}
