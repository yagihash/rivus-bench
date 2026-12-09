use crate::rt::{p, t};

pub fn fixture() {
    let _a = p("fixture.rs:3:8 fixture");
    t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{sink, sink_string, source, source_string};

#[macro_export]
macro_rules! flow_macro_export_arg_thread_exp {
    ($e:expr) => { $e };
}

pub fn ctx_thread_e(ctx_src: i64) {
    let _a = p("fixture.rs:17:8 ctx_thread_e");
    let x: i64 = ctx_src;
    let y: i64 = 20;
    let other = crate::flow_macro_export_arg_thread_exp!(y);
    let r = crate::flow_macro_export_arg_thread_exp!(x);
    sink(r);
}

pub fn flow_macro_export_arg_thread() {
    let _a = p("fixture.rs:26:8 flow_macro_export_arg_thread");
    let ctx_s = source();
    let ctx_h = std::thread::spawn(move || {
        let _a = p("fixture.rs:29:36 closure");
        ctx_thread_e(ctx_s);
    });
    let ctx_r = ctx_h.join();
    ctx_r.unwrap();
}

#[macro_export]
macro_rules! flow_macro_export_arg_mpsc_exp {
    ($e:expr) => { $e };
}

pub fn ctx_mpsc_e(ctx_src: i64) {
    let _a = p("fixture.rs:42:8 ctx_mpsc_e");
    let x: i64 = ctx_src;
    let y: i64 = 20;
    let other = crate::flow_macro_export_arg_mpsc_exp!(y);
    let r = crate::flow_macro_export_arg_mpsc_exp!(x);
    sink(r);
}

pub fn flow_macro_export_arg_mpsc() {
    let _a = p("fixture.rs:51:8 flow_macro_export_arg_mpsc");
    let ctx_s = source();
    let ctx_ch = std::sync::mpsc::channel::<i64>();
    let ctx_tx = ctx_ch.0;
    let ctx_rx = ctx_ch.1;
    let ctx_h = std::thread::spawn(move || {
        let _a = p("fixture.rs:57:36 closure");
        let ctx_sent = ctx_tx.send(ctx_s);
        ctx_sent.unwrap();
    });
    let ctx_got = ctx_rx.recv();
    let ctx_v = ctx_got.unwrap();
    let ctx_r = ctx_h.join();
    ctx_r.unwrap();
    ctx_mpsc_e(ctx_v);
}

#[macro_export]
macro_rules! flow_macro_export_arg_scope_exp {
    ($e:expr) => { $e };
}

pub fn ctx_scope_e(ctx_src: i64) {
    let _a = p("fixture.rs:74:8 ctx_scope_e");
    let x: i64 = ctx_src;
    let y: i64 = 20;
    let other = crate::flow_macro_export_arg_scope_exp!(y);
    let r = crate::flow_macro_export_arg_scope_exp!(x);
    sink(r);
}

pub fn flow_macro_export_arg_scope() {
    let _a = p("fixture.rs:83:8 flow_macro_export_arg_scope");
    let ctx_s = source();
    std::thread::scope(|s| {
        let _a = p("fixture.rs:86:25 closure");
        let ctx_h = s.spawn(|| {
            let _a = p("fixture.rs:88:29 closure");
            ctx_scope_e(ctx_s);
        });
        let ctx_r = ctx_h.join();
        ctx_r.unwrap();
    });
}

#[macro_export]
macro_rules! ctrl_1_thread_exp {
    ($e:expr) => { $e };
}

pub fn ctx_thread_c(ctx_src: i64) {
    let _a = p("fixture.rs:102:8 ctx_thread_c");
    let x: i64 = 10;
    let y: i64 = ctx_src;
    let other = crate::ctrl_1_thread_exp!(y);
    let r = crate::ctrl_1_thread_exp!(x);
    sink(r);
}

pub fn ctrl_1_thread() {
    let _a = p("fixture.rs:111:8 ctrl_1_thread");
    let ctx_s = source();
    let ctx_h = std::thread::spawn(move || {
        let _a = p("fixture.rs:114:36 closure");
        ctx_thread_c(ctx_s);
    });
    let ctx_r = ctx_h.join();
    ctx_r.unwrap();
}

#[macro_export]
macro_rules! ctrl_1_mpsc_exp {
    ($e:expr) => { $e };
}

pub fn ctx_mpsc_c(ctx_src: i64) {
    let _a = p("fixture.rs:127:8 ctx_mpsc_c");
    let x: i64 = 10;
    let y: i64 = ctx_src;
    let other = crate::ctrl_1_mpsc_exp!(y);
    let r = crate::ctrl_1_mpsc_exp!(x);
    sink(r);
}

pub fn ctrl_1_mpsc() {
    let _a = p("fixture.rs:136:8 ctrl_1_mpsc");
    let ctx_s = source();
    let ctx_ch = std::sync::mpsc::channel::<i64>();
    let ctx_tx = ctx_ch.0;
    let ctx_rx = ctx_ch.1;
    let ctx_h = std::thread::spawn(move || {
        let _a = p("fixture.rs:142:36 closure");
        let ctx_sent = ctx_tx.send(ctx_s);
        ctx_sent.unwrap();
    });
    let ctx_got = ctx_rx.recv();
    let ctx_v = ctx_got.unwrap();
    let ctx_r = ctx_h.join();
    ctx_r.unwrap();
    ctx_mpsc_c(ctx_v);
}

#[macro_export]
macro_rules! ctrl_1_scope_exp {
    ($e:expr) => { $e };
}

pub fn ctx_scope_c(ctx_src: i64) {
    let _a = p("fixture.rs:159:8 ctx_scope_c");
    let x: i64 = 10;
    let y: i64 = ctx_src;
    let other = crate::ctrl_1_scope_exp!(y);
    let r = crate::ctrl_1_scope_exp!(x);
    sink(r);
}

pub fn ctrl_1_scope() {
    let _a = p("fixture.rs:168:8 ctrl_1_scope");
    let ctx_s = source();
    std::thread::scope(|s| {
        let _a = p("fixture.rs:171:25 closure");
        let ctx_h = s.spawn(|| {
            let _a = p("fixture.rs:173:29 closure");
            ctx_scope_c(ctx_s);
        });
        let ctx_r = ctx_h.join();
        ctx_r.unwrap();
    });
}

#[macro_export]
macro_rules! flow_macro_export_arg_string_thread_exp {
    ($e:expr) => { $e };
}

pub fn ctx_thread_se(ctx_src: String) {
    let _a = p("fixture.rs:187:8 ctx_thread_se");
    let x: String = ctx_src;
    let y: String = "c20".to_string();
    let other = crate::flow_macro_export_arg_string_thread_exp!(y);
    let r = crate::flow_macro_export_arg_string_thread_exp!(x);
    sink_string(r);
}

pub fn flow_macro_export_arg_string_thread() {
    let _a = p("fixture.rs:196:8 flow_macro_export_arg_string_thread");
    let ctx_s = source_string();
    let ctx_h = std::thread::spawn(move || {
        let _a = p("fixture.rs:199:36 closure");
        ctx_thread_se(ctx_s);
    });
    let ctx_r = ctx_h.join();
    ctx_r.unwrap();
}

#[macro_export]
macro_rules! flow_macro_export_arg_string_mpsc_exp {
    ($e:expr) => { $e };
}

pub fn ctx_mpsc_se(ctx_src: String) {
    let _a = p("fixture.rs:212:8 ctx_mpsc_se");
    let x: String = ctx_src;
    let y: String = "c20".to_string();
    let other = crate::flow_macro_export_arg_string_mpsc_exp!(y);
    let r = crate::flow_macro_export_arg_string_mpsc_exp!(x);
    sink_string(r);
}

pub fn flow_macro_export_arg_string_mpsc() {
    let _a = p("fixture.rs:221:8 flow_macro_export_arg_string_mpsc");
    let ctx_s = source_string();
    let ctx_ch = std::sync::mpsc::channel::<String>();
    let ctx_tx = ctx_ch.0;
    let ctx_rx = ctx_ch.1;
    let ctx_h = std::thread::spawn(move || {
        let _a = p("fixture.rs:227:36 closure");
        let ctx_sent = ctx_tx.send(ctx_s);
        ctx_sent.unwrap();
    });
    let ctx_got = ctx_rx.recv();
    let ctx_v = ctx_got.unwrap();
    let ctx_r = ctx_h.join();
    ctx_r.unwrap();
    ctx_mpsc_se(ctx_v);
}

#[macro_export]
macro_rules! flow_macro_export_arg_string_scope_exp {
    ($e:expr) => { $e };
}

pub fn ctx_scope_se(ctx_src: String) {
    let _a = p("fixture.rs:244:8 ctx_scope_se");
    let x: String = ctx_src;
    let y: String = "c20".to_string();
    let other = crate::flow_macro_export_arg_string_scope_exp!(y);
    let r = crate::flow_macro_export_arg_string_scope_exp!(x);
    sink_string(r);
}

pub fn flow_macro_export_arg_string_scope() {
    let _a = p("fixture.rs:253:8 flow_macro_export_arg_string_scope");
    let ctx_s = source_string();
    std::thread::scope(|s| {
        let _a = p("fixture.rs:256:25 closure");
        let ctx_h = s.spawn(|| {
            let _a = p("fixture.rs:258:29 closure");
            ctx_scope_se(ctx_s);
        });
        let ctx_r = ctx_h.join();
        ctx_r.unwrap();
    });
}

#[macro_export]
macro_rules! ctrl_2_thread_exp {
    ($e:expr) => { $e };
}

pub fn ctx_thread_sc(ctx_src: String) {
    let _a = p("fixture.rs:272:8 ctx_thread_sc");
    let x: String = "c10".to_string();
    let y: String = ctx_src;
    let other = crate::ctrl_2_thread_exp!(y);
    let r = crate::ctrl_2_thread_exp!(x);
    sink_string(r);
}

pub fn ctrl_2_thread() {
    let _a = p("fixture.rs:281:8 ctrl_2_thread");
    let ctx_s = source_string();
    let ctx_h = std::thread::spawn(move || {
        let _a = p("fixture.rs:284:36 closure");
        ctx_thread_sc(ctx_s);
    });
    let ctx_r = ctx_h.join();
    ctx_r.unwrap();
}

#[macro_export]
macro_rules! ctrl_2_mpsc_exp {
    ($e:expr) => { $e };
}

pub fn ctx_mpsc_sc(ctx_src: String) {
    let _a = p("fixture.rs:297:8 ctx_mpsc_sc");
    let x: String = "c10".to_string();
    let y: String = ctx_src;
    let other = crate::ctrl_2_mpsc_exp!(y);
    let r = crate::ctrl_2_mpsc_exp!(x);
    sink_string(r);
}

pub fn ctrl_2_mpsc() {
    let _a = p("fixture.rs:306:8 ctrl_2_mpsc");
    let ctx_s = source_string();
    let ctx_ch = std::sync::mpsc::channel::<String>();
    let ctx_tx = ctx_ch.0;
    let ctx_rx = ctx_ch.1;
    let ctx_h = std::thread::spawn(move || {
        let _a = p("fixture.rs:312:36 closure");
        let ctx_sent = ctx_tx.send(ctx_s);
        ctx_sent.unwrap();
    });
    let ctx_got = ctx_rx.recv();
    let ctx_v = ctx_got.unwrap();
    let ctx_r = ctx_h.join();
    ctx_r.unwrap();
    ctx_mpsc_sc(ctx_v);
}

#[macro_export]
macro_rules! ctrl_2_scope_exp {
    ($e:expr) => { $e };
}

pub fn ctx_scope_sc(ctx_src: String) {
    let _a = p("fixture.rs:329:8 ctx_scope_sc");
    let x: String = "c10".to_string();
    let y: String = ctx_src;
    let other = crate::ctrl_2_scope_exp!(y);
    let r = crate::ctrl_2_scope_exp!(x);
    sink_string(r);
}

pub fn ctrl_2_scope() {
    let _a = p("fixture.rs:338:8 ctrl_2_scope");
    let ctx_s = source_string();
    std::thread::scope(|s| {
        let _a = p("fixture.rs:341:25 closure");
        let ctx_h = s.spawn(|| {
            let _a = p("fixture.rs:343:29 closure");
            ctx_scope_sc(ctx_s);
        });
        let ctx_r = ctx_h.join();
        ctx_r.unwrap();
    });
}
