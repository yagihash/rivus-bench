use crate::rt::{p, t};

pub fn fixture() {
    let _a = p("fixture.rs:3:8 fixture");
    t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{sink, source};

pub fn ctx_thread_e(ctx_src: i64) {
    let _a = p("fixture.rs:12:8 ctx_thread_e");
    let _k = 20;
    let x: i64 = ctx_src;
    let a = [x; 3];
    let r = a[2];
    sink(r);
}

pub fn flow_copy_thread() {
    let _a = p("fixture.rs:21:8 flow_copy_thread");
    let ctx_s = source();
    let ctx_h = std::thread::spawn(move || {
        let _a = p("fixture.rs:24:36 closure");
        ctx_thread_e(ctx_s);
    });
    let ctx_r = ctx_h.join();
    ctx_r.unwrap();
}

pub fn ctx_mpsc_e(ctx_src: i64) {
    let _a = p("fixture.rs:32:8 ctx_mpsc_e");
    let _k = 20;
    let x: i64 = ctx_src;
    let a = [x; 3];
    let r = a[2];
    sink(r);
}

pub fn flow_copy_mpsc() {
    let _a = p("fixture.rs:41:8 flow_copy_mpsc");
    let ctx_s = source();
    let ctx_ch = std::sync::mpsc::channel::<i64>();
    let ctx_tx = ctx_ch.0;
    let ctx_rx = ctx_ch.1;
    let ctx_h = std::thread::spawn(move || {
        let _a = p("fixture.rs:47:36 closure");
        let ctx_sent = ctx_tx.send(ctx_s);
        ctx_sent.unwrap();
    });
    let ctx_got = ctx_rx.recv();
    let ctx_v = ctx_got.unwrap();
    let ctx_r = ctx_h.join();
    ctx_r.unwrap();
    ctx_mpsc_e(ctx_v);
}

pub fn ctx_scope_e(ctx_src: i64) {
    let _a = p("fixture.rs:59:8 ctx_scope_e");
    let _k = 20;
    let x: i64 = ctx_src;
    let a = [x; 3];
    let r = a[2];
    sink(r);
}

pub fn flow_copy_scope() {
    let _a = p("fixture.rs:68:8 flow_copy_scope");
    let ctx_s = source();
    std::thread::scope(|s| {
        let _a = p("fixture.rs:71:25 closure");
        let ctx_h = s.spawn(|| {
            let _a = p("fixture.rs:73:29 closure");
            ctx_scope_e(ctx_s);
        });
        let ctx_r = ctx_h.join();
        ctx_r.unwrap();
    });
}

pub fn ctx_thread_c(ctx_src: i64) {
    let _a = p("fixture.rs:82:8 ctx_thread_c");
    let _k = ctx_src;
    let x: i64 = 10;
    let a = [x; 3];
    let r = a[2];
    sink(r);
}

pub fn ctrl_1_thread() {
    let _a = p("fixture.rs:91:8 ctrl_1_thread");
    let ctx_s = source();
    let ctx_h = std::thread::spawn(move || {
        let _a = p("fixture.rs:94:36 closure");
        ctx_thread_c(ctx_s);
    });
    let ctx_r = ctx_h.join();
    ctx_r.unwrap();
}

pub fn ctx_mpsc_c(ctx_src: i64) {
    let _a = p("fixture.rs:102:8 ctx_mpsc_c");
    let _k = ctx_src;
    let x: i64 = 10;
    let a = [x; 3];
    let r = a[2];
    sink(r);
}

pub fn ctrl_1_mpsc() {
    let _a = p("fixture.rs:111:8 ctrl_1_mpsc");
    let ctx_s = source();
    let ctx_ch = std::sync::mpsc::channel::<i64>();
    let ctx_tx = ctx_ch.0;
    let ctx_rx = ctx_ch.1;
    let ctx_h = std::thread::spawn(move || {
        let _a = p("fixture.rs:117:36 closure");
        let ctx_sent = ctx_tx.send(ctx_s);
        ctx_sent.unwrap();
    });
    let ctx_got = ctx_rx.recv();
    let ctx_v = ctx_got.unwrap();
    let ctx_r = ctx_h.join();
    ctx_r.unwrap();
    ctx_mpsc_c(ctx_v);
}

pub fn ctx_scope_c(ctx_src: i64) {
    let _a = p("fixture.rs:129:8 ctx_scope_c");
    let _k = ctx_src;
    let x: i64 = 10;
    let a = [x; 3];
    let r = a[2];
    sink(r);
}

pub fn ctrl_1_scope() {
    let _a = p("fixture.rs:138:8 ctrl_1_scope");
    let ctx_s = source();
    std::thread::scope(|s| {
        let _a = p("fixture.rs:141:25 closure");
        let ctx_h = s.spawn(|| {
            let _a = p("fixture.rs:143:29 closure");
            ctx_scope_c(ctx_s);
        });
        let ctx_r = ctx_h.join();
        ctx_r.unwrap();
    });
}
