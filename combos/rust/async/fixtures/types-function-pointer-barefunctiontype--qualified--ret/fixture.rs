use crate::rt::{p, t};

pub fn fixture() {
    let _a = p("fixture.rs:3:8 fixture");
    t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{sink, source};

#[allow(improper_ctypes_definitions)]
extern "C" fn flow_arg_thread_ext(x: i64) -> i64 { x }

pub fn ctx_thread_e(ctx_src: i64) -> i64 {
    let _a = p("fixture.rs:15:8 ctx_thread_e");
    let a: i64 = ctx_src;
    let u: i64 = 20;
    #[allow(improper_ctypes_definitions)]
    let f: unsafe extern "C" fn(i64) -> i64 = flow_arg_thread_ext;
    let r = unsafe { f(a) };
    r
}

pub fn flow_arg_thread() {
    let _a = p("fixture.rs:25:8 flow_arg_thread");
    let ctx_s = source();
    let ctx_h = std::thread::spawn(move || -> i64 {
        let _a = p("fixture.rs:28:36 closure");
        ctx_thread_e(ctx_s)
    });
    let ctx_j = ctx_h.join();
    let ctx_r = ctx_j.unwrap();
    sink(ctx_r);
}

#[allow(improper_ctypes_definitions)]
extern "C" fn flow_arg_mpsc_ext(x: i64) -> i64 { x }

pub fn ctx_mpsc_e(ctx_src: i64) -> i64 {
    let _a = p("fixture.rs:40:8 ctx_mpsc_e");
    let a: i64 = ctx_src;
    let u: i64 = 20;
    #[allow(improper_ctypes_definitions)]
    let f: unsafe extern "C" fn(i64) -> i64 = flow_arg_mpsc_ext;
    let r = unsafe { f(a) };
    r
}

pub fn flow_arg_mpsc() {
    let _a = p("fixture.rs:50:8 flow_arg_mpsc");
    let ctx_s = source();
    let ctx_ch = std::sync::mpsc::channel::<i64>();
    let ctx_tx = ctx_ch.0;
    let ctx_rx = ctx_ch.1;
    let ctx_h = std::thread::spawn(move || {
        let _a = p("fixture.rs:56:36 closure");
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

#[allow(improper_ctypes_definitions)]
extern "C" fn flow_arg_scope_ext(x: i64) -> i64 { x }

pub fn ctx_scope_e(ctx_src: i64) -> i64 {
    let _a = p("fixture.rs:72:8 ctx_scope_e");
    let a: i64 = ctx_src;
    let u: i64 = 20;
    #[allow(improper_ctypes_definitions)]
    let f: unsafe extern "C" fn(i64) -> i64 = flow_arg_scope_ext;
    let r = unsafe { f(a) };
    r
}

pub fn flow_arg_scope() {
    let _a = p("fixture.rs:82:8 flow_arg_scope");
    let ctx_s = source();
    let ctx_r = std::thread::scope(|s| -> i64 {
        let _a = p("fixture.rs:85:37 closure");
        let ctx_h = s.spawn(|| -> i64 {
            let _a = p("fixture.rs:87:29 closure");
            ctx_scope_e(ctx_s)
        });
        let ctx_j = ctx_h.join();
        ctx_j.unwrap()
    });
    sink(ctx_r);
}

#[allow(improper_ctypes_definitions)]
extern "C" fn ctrl_1_thread_ext(x: i64) -> i64 { x }

pub fn ctx_thread_c(ctx_src: i64) -> i64 {
    let _a = p("fixture.rs:100:8 ctx_thread_c");
    let a: i64 = 10;
    let u: i64 = ctx_src;
    #[allow(improper_ctypes_definitions)]
    let f: unsafe extern "C" fn(i64) -> i64 = ctrl_1_thread_ext;
    let r = unsafe { f(a) };
    r
}

pub fn ctrl_1_thread() {
    let _a = p("fixture.rs:110:8 ctrl_1_thread");
    let ctx_s = source();
    let ctx_h = std::thread::spawn(move || -> i64 {
        let _a = p("fixture.rs:113:36 closure");
        ctx_thread_c(ctx_s)
    });
    let ctx_j = ctx_h.join();
    let ctx_r = ctx_j.unwrap();
    sink(ctx_r);
}

#[allow(improper_ctypes_definitions)]
extern "C" fn ctrl_1_mpsc_ext(x: i64) -> i64 { x }

pub fn ctx_mpsc_c(ctx_src: i64) -> i64 {
    let _a = p("fixture.rs:125:8 ctx_mpsc_c");
    let a: i64 = 10;
    let u: i64 = ctx_src;
    #[allow(improper_ctypes_definitions)]
    let f: unsafe extern "C" fn(i64) -> i64 = ctrl_1_mpsc_ext;
    let r = unsafe { f(a) };
    r
}

pub fn ctrl_1_mpsc() {
    let _a = p("fixture.rs:135:8 ctrl_1_mpsc");
    let ctx_s = source();
    let ctx_ch = std::sync::mpsc::channel::<i64>();
    let ctx_tx = ctx_ch.0;
    let ctx_rx = ctx_ch.1;
    let ctx_h = std::thread::spawn(move || {
        let _a = p("fixture.rs:141:36 closure");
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

#[allow(improper_ctypes_definitions)]
extern "C" fn ctrl_1_scope_ext(x: i64) -> i64 { x }

pub fn ctx_scope_c(ctx_src: i64) -> i64 {
    let _a = p("fixture.rs:157:8 ctx_scope_c");
    let a: i64 = 10;
    let u: i64 = ctx_src;
    #[allow(improper_ctypes_definitions)]
    let f: unsafe extern "C" fn(i64) -> i64 = ctrl_1_scope_ext;
    let r = unsafe { f(a) };
    r
}

pub fn ctrl_1_scope() {
    let _a = p("fixture.rs:167:8 ctrl_1_scope");
    let ctx_s = source();
    let ctx_r = std::thread::scope(|s| -> i64 {
        let _a = p("fixture.rs:170:37 closure");
        let ctx_h = s.spawn(|| -> i64 {
            let _a = p("fixture.rs:172:29 closure");
            ctx_scope_c(ctx_s)
        });
        let ctx_j = ctx_h.join();
        ctx_j.unwrap()
    });
    sink(ctx_r);
}
