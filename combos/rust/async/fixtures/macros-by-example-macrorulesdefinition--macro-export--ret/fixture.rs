use crate::rt::{p, t};

pub fn fixture() {
    let _a = p("fixture.rs:3:8 fixture");
    t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{sink, source};

#[macro_export]
macro_rules! flow_macro_export_arg_thread_exp {
    ($e:expr) => { $e };
}

pub fn ctx_thread_e(ctx_src: i64) -> i64 {
    let _a = p("fixture.rs:17:8 ctx_thread_e");
    let x: i64 = ctx_src;
    let y: i64 = 20;
    let other = crate::flow_macro_export_arg_thread_exp!(y);
    let r = crate::flow_macro_export_arg_thread_exp!(x);
    r
}

pub fn flow_macro_export_arg_thread() {
    let _a = p("fixture.rs:26:8 flow_macro_export_arg_thread");
    let ctx_s = source();
    let ctx_h = std::thread::spawn(move || -> i64 {
        let _a = p("fixture.rs:29:36 closure");
        ctx_thread_e(ctx_s)
    });
    let ctx_j = ctx_h.join();
    let ctx_r = ctx_j.unwrap();
    sink(ctx_r);
}

#[macro_export]
macro_rules! flow_macro_export_arg_mpsc_exp {
    ($e:expr) => { $e };
}

pub fn ctx_mpsc_e(ctx_src: i64) -> i64 {
    let _a = p("fixture.rs:43:8 ctx_mpsc_e");
    let x: i64 = ctx_src;
    let y: i64 = 20;
    let other = crate::flow_macro_export_arg_mpsc_exp!(y);
    let r = crate::flow_macro_export_arg_mpsc_exp!(x);
    r
}

pub fn flow_macro_export_arg_mpsc() {
    let _a = p("fixture.rs:52:8 flow_macro_export_arg_mpsc");
    let ctx_s = source();
    let ctx_ch = std::sync::mpsc::channel::<i64>();
    let ctx_tx = ctx_ch.0;
    let ctx_rx = ctx_ch.1;
    let ctx_h = std::thread::spawn(move || {
        let _a = p("fixture.rs:58:36 closure");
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

#[macro_export]
macro_rules! flow_macro_export_arg_scope_exp {
    ($e:expr) => { $e };
}

pub fn ctx_scope_e(ctx_src: i64) -> i64 {
    let _a = p("fixture.rs:76:8 ctx_scope_e");
    let x: i64 = ctx_src;
    let y: i64 = 20;
    let other = crate::flow_macro_export_arg_scope_exp!(y);
    let r = crate::flow_macro_export_arg_scope_exp!(x);
    r
}

pub fn flow_macro_export_arg_scope() {
    let _a = p("fixture.rs:85:8 flow_macro_export_arg_scope");
    let ctx_s = source();
    let ctx_r = std::thread::scope(|s| -> i64 {
        let _a = p("fixture.rs:88:37 closure");
        let ctx_h = s.spawn(|| -> i64 {
            let _a = p("fixture.rs:90:29 closure");
            ctx_scope_e(ctx_s)
        });
        let ctx_j = ctx_h.join();
        ctx_j.unwrap()
    });
    sink(ctx_r);
}

#[macro_export]
macro_rules! ctrl_1_thread_exp {
    ($e:expr) => { $e };
}

pub fn ctx_thread_c(ctx_src: i64) -> i64 {
    let _a = p("fixture.rs:105:8 ctx_thread_c");
    let x: i64 = 10;
    let y: i64 = ctx_src;
    let other = crate::ctrl_1_thread_exp!(y);
    let r = crate::ctrl_1_thread_exp!(x);
    r
}

pub fn ctrl_1_thread() {
    let _a = p("fixture.rs:114:8 ctrl_1_thread");
    let ctx_s = source();
    let ctx_h = std::thread::spawn(move || -> i64 {
        let _a = p("fixture.rs:117:36 closure");
        ctx_thread_c(ctx_s)
    });
    let ctx_j = ctx_h.join();
    let ctx_r = ctx_j.unwrap();
    sink(ctx_r);
}

#[macro_export]
macro_rules! ctrl_1_mpsc_exp {
    ($e:expr) => { $e };
}

pub fn ctx_mpsc_c(ctx_src: i64) -> i64 {
    let _a = p("fixture.rs:131:8 ctx_mpsc_c");
    let x: i64 = 10;
    let y: i64 = ctx_src;
    let other = crate::ctrl_1_mpsc_exp!(y);
    let r = crate::ctrl_1_mpsc_exp!(x);
    r
}

pub fn ctrl_1_mpsc() {
    let _a = p("fixture.rs:140:8 ctrl_1_mpsc");
    let ctx_s = source();
    let ctx_ch = std::sync::mpsc::channel::<i64>();
    let ctx_tx = ctx_ch.0;
    let ctx_rx = ctx_ch.1;
    let ctx_h = std::thread::spawn(move || {
        let _a = p("fixture.rs:146:36 closure");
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

#[macro_export]
macro_rules! ctrl_1_scope_exp {
    ($e:expr) => { $e };
}

pub fn ctx_scope_c(ctx_src: i64) -> i64 {
    let _a = p("fixture.rs:164:8 ctx_scope_c");
    let x: i64 = 10;
    let y: i64 = ctx_src;
    let other = crate::ctrl_1_scope_exp!(y);
    let r = crate::ctrl_1_scope_exp!(x);
    r
}

pub fn ctrl_1_scope() {
    let _a = p("fixture.rs:173:8 ctrl_1_scope");
    let ctx_s = source();
    let ctx_r = std::thread::scope(|s| -> i64 {
        let _a = p("fixture.rs:176:37 closure");
        let ctx_h = s.spawn(|| -> i64 {
            let _a = p("fixture.rs:178:29 closure");
            ctx_scope_c(ctx_s)
        });
        let ctx_j = ctx_h.join();
        ctx_j.unwrap()
    });
    sink(ctx_r);
}
