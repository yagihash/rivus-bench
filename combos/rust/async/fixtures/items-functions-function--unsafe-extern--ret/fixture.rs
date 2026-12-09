use crate::rt::{p, t};

pub fn fixture() {
    let _a = p("fixture.rs:3:8 fixture");
    t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{sink, source};

#[allow(improper_ctypes_definitions)]
unsafe extern "C" fn flow_arg_thread_id(a: i64) -> i64 { a }

pub fn ctx_thread_e(ctx_src: i64) -> i64 {
    let _a = p("fixture.rs:15:8 ctx_thread_e");
    let a: i64 = ctx_src;
    let u: i64 = 20;
    let r = unsafe { flow_arg_thread_id(a) };
    r
}

pub fn flow_arg_thread() {
    let _a = p("fixture.rs:23:8 flow_arg_thread");
    let ctx_s = source();
    let ctx_h = std::thread::spawn(move || -> i64 {
        let _a = p("fixture.rs:26:36 closure");
        ctx_thread_e(ctx_s)
    });
    let ctx_j = ctx_h.join();
    let ctx_r = ctx_j.unwrap();
    sink(ctx_r);
}

#[allow(improper_ctypes_definitions)]
unsafe extern "C" fn flow_arg_mpsc_id(a: i64) -> i64 { a }

pub fn ctx_mpsc_e(ctx_src: i64) -> i64 {
    let _a = p("fixture.rs:38:8 ctx_mpsc_e");
    let a: i64 = ctx_src;
    let u: i64 = 20;
    let r = unsafe { flow_arg_mpsc_id(a) };
    r
}

pub fn flow_arg_mpsc() {
    let _a = p("fixture.rs:46:8 flow_arg_mpsc");
    let ctx_s = source();
    let ctx_ch = std::sync::mpsc::channel::<i64>();
    let ctx_tx = ctx_ch.0;
    let ctx_rx = ctx_ch.1;
    let ctx_h = std::thread::spawn(move || {
        let _a = p("fixture.rs:52:36 closure");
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
unsafe extern "C" fn flow_arg_scope_id(a: i64) -> i64 { a }

pub fn ctx_scope_e(ctx_src: i64) -> i64 {
    let _a = p("fixture.rs:68:8 ctx_scope_e");
    let a: i64 = ctx_src;
    let u: i64 = 20;
    let r = unsafe { flow_arg_scope_id(a) };
    r
}

pub fn flow_arg_scope() {
    let _a = p("fixture.rs:76:8 flow_arg_scope");
    let ctx_s = source();
    let ctx_r = std::thread::scope(|s| -> i64 {
        let _a = p("fixture.rs:79:37 closure");
        let ctx_h = s.spawn(|| -> i64 {
            let _a = p("fixture.rs:81:29 closure");
            ctx_scope_e(ctx_s)
        });
        let ctx_j = ctx_h.join();
        ctx_j.unwrap()
    });
    sink(ctx_r);
}

#[allow(improper_ctypes_definitions)]
unsafe extern "C" fn ctrl_1_thread_id(a: i64) -> i64 { a }

pub fn ctx_thread_c(ctx_src: i64) -> i64 {
    let _a = p("fixture.rs:94:8 ctx_thread_c");
    let a: i64 = 10;
    let u: i64 = ctx_src;
    let r = unsafe { ctrl_1_thread_id(a) };
    r
}

pub fn ctrl_1_thread() {
    let _a = p("fixture.rs:102:8 ctrl_1_thread");
    let ctx_s = source();
    let ctx_h = std::thread::spawn(move || -> i64 {
        let _a = p("fixture.rs:105:36 closure");
        ctx_thread_c(ctx_s)
    });
    let ctx_j = ctx_h.join();
    let ctx_r = ctx_j.unwrap();
    sink(ctx_r);
}

#[allow(improper_ctypes_definitions)]
unsafe extern "C" fn ctrl_1_mpsc_id(a: i64) -> i64 { a }

pub fn ctx_mpsc_c(ctx_src: i64) -> i64 {
    let _a = p("fixture.rs:117:8 ctx_mpsc_c");
    let a: i64 = 10;
    let u: i64 = ctx_src;
    let r = unsafe { ctrl_1_mpsc_id(a) };
    r
}

pub fn ctrl_1_mpsc() {
    let _a = p("fixture.rs:125:8 ctrl_1_mpsc");
    let ctx_s = source();
    let ctx_ch = std::sync::mpsc::channel::<i64>();
    let ctx_tx = ctx_ch.0;
    let ctx_rx = ctx_ch.1;
    let ctx_h = std::thread::spawn(move || {
        let _a = p("fixture.rs:131:36 closure");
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
unsafe extern "C" fn ctrl_1_scope_id(a: i64) -> i64 { a }

pub fn ctx_scope_c(ctx_src: i64) -> i64 {
    let _a = p("fixture.rs:147:8 ctx_scope_c");
    let a: i64 = 10;
    let u: i64 = ctx_src;
    let r = unsafe { ctrl_1_scope_id(a) };
    r
}

pub fn ctrl_1_scope() {
    let _a = p("fixture.rs:155:8 ctrl_1_scope");
    let ctx_s = source();
    let ctx_r = std::thread::scope(|s| -> i64 {
        let _a = p("fixture.rs:158:37 closure");
        let ctx_h = s.spawn(|| -> i64 {
            let _a = p("fixture.rs:160:29 closure");
            ctx_scope_c(ctx_s)
        });
        let ctx_j = ctx_h.join();
        ctx_j.unwrap()
    });
    sink(ctx_r);
}
