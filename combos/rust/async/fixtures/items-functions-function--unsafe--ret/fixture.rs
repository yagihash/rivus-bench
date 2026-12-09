use crate::rt::{p, t};

pub fn fixture() {
    let _a = p("fixture.rs:3:8 fixture");
    t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{sink, source};

unsafe fn flow_arg_thread_id(a: i64) -> i64 { a }

pub fn ctx_thread_e(ctx_src: i64) -> i64 {
    let _a = p("fixture.rs:14:8 ctx_thread_e");
    let a: i64 = ctx_src;
    let u: i64 = 20;
    let r = unsafe { flow_arg_thread_id(a) };
    r
}

pub fn flow_arg_thread() {
    let _a = p("fixture.rs:22:8 flow_arg_thread");
    let ctx_s = source();
    let ctx_h = std::thread::spawn(move || -> i64 {
        let _a = p("fixture.rs:25:36 closure");
        ctx_thread_e(ctx_s)
    });
    let ctx_j = ctx_h.join();
    let ctx_r = ctx_j.unwrap();
    sink(ctx_r);
}

unsafe fn flow_arg_mpsc_id(a: i64) -> i64 { a }

pub fn ctx_mpsc_e(ctx_src: i64) -> i64 {
    let _a = p("fixture.rs:36:8 ctx_mpsc_e");
    let a: i64 = ctx_src;
    let u: i64 = 20;
    let r = unsafe { flow_arg_mpsc_id(a) };
    r
}

pub fn flow_arg_mpsc() {
    let _a = p("fixture.rs:44:8 flow_arg_mpsc");
    let ctx_s = source();
    let ctx_ch = std::sync::mpsc::channel::<i64>();
    let ctx_tx = ctx_ch.0;
    let ctx_rx = ctx_ch.1;
    let ctx_h = std::thread::spawn(move || {
        let _a = p("fixture.rs:50:36 closure");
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

unsafe fn flow_arg_scope_id(a: i64) -> i64 { a }

pub fn ctx_scope_e(ctx_src: i64) -> i64 {
    let _a = p("fixture.rs:65:8 ctx_scope_e");
    let a: i64 = ctx_src;
    let u: i64 = 20;
    let r = unsafe { flow_arg_scope_id(a) };
    r
}

pub fn flow_arg_scope() {
    let _a = p("fixture.rs:73:8 flow_arg_scope");
    let ctx_s = source();
    let ctx_r = std::thread::scope(|s| -> i64 {
        let _a = p("fixture.rs:76:37 closure");
        let ctx_h = s.spawn(|| -> i64 {
            let _a = p("fixture.rs:78:29 closure");
            ctx_scope_e(ctx_s)
        });
        let ctx_j = ctx_h.join();
        ctx_j.unwrap()
    });
    sink(ctx_r);
}

unsafe fn ctrl_1_thread_id(a: i64) -> i64 { a }

pub fn ctx_thread_c(ctx_src: i64) -> i64 {
    let _a = p("fixture.rs:90:8 ctx_thread_c");
    let a: i64 = 10;
    let u: i64 = ctx_src;
    let r = unsafe { ctrl_1_thread_id(a) };
    r
}

pub fn ctrl_1_thread() {
    let _a = p("fixture.rs:98:8 ctrl_1_thread");
    let ctx_s = source();
    let ctx_h = std::thread::spawn(move || -> i64 {
        let _a = p("fixture.rs:101:36 closure");
        ctx_thread_c(ctx_s)
    });
    let ctx_j = ctx_h.join();
    let ctx_r = ctx_j.unwrap();
    sink(ctx_r);
}

unsafe fn ctrl_1_mpsc_id(a: i64) -> i64 { a }

pub fn ctx_mpsc_c(ctx_src: i64) -> i64 {
    let _a = p("fixture.rs:112:8 ctx_mpsc_c");
    let a: i64 = 10;
    let u: i64 = ctx_src;
    let r = unsafe { ctrl_1_mpsc_id(a) };
    r
}

pub fn ctrl_1_mpsc() {
    let _a = p("fixture.rs:120:8 ctrl_1_mpsc");
    let ctx_s = source();
    let ctx_ch = std::sync::mpsc::channel::<i64>();
    let ctx_tx = ctx_ch.0;
    let ctx_rx = ctx_ch.1;
    let ctx_h = std::thread::spawn(move || {
        let _a = p("fixture.rs:126:36 closure");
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

unsafe fn ctrl_1_scope_id(a: i64) -> i64 { a }

pub fn ctx_scope_c(ctx_src: i64) -> i64 {
    let _a = p("fixture.rs:141:8 ctx_scope_c");
    let a: i64 = 10;
    let u: i64 = ctx_src;
    let r = unsafe { ctrl_1_scope_id(a) };
    r
}

pub fn ctrl_1_scope() {
    let _a = p("fixture.rs:149:8 ctrl_1_scope");
    let ctx_s = source();
    let ctx_r = std::thread::scope(|s| -> i64 {
        let _a = p("fixture.rs:152:37 closure");
        let ctx_h = s.spawn(|| -> i64 {
            let _a = p("fixture.rs:154:29 closure");
            ctx_scope_c(ctx_s)
        });
        let ctx_j = ctx_h.join();
        ctx_j.unwrap()
    });
    sink(ctx_r);
}
