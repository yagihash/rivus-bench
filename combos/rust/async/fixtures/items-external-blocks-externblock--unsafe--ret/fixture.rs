use crate::rt::{p, t};

pub fn fixture() {
    let _a = p("fixture.rs:3:8 fixture");
    t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{sink, source};

#[allow(improper_ctypes_definitions)]
#[unsafe(export_name = "flow_arg_thread_id")]
extern "C"
fn flow_arg_thread_id(x: i64) -> i64 {
    let _a = p("fixture.rs:15:4 flow_arg_thread_id");
    x
}

mod flow_arg_thread_ffi {
    #[allow(improper_ctypes)]
    unsafe extern "C" {
        pub unsafe fn flow_arg_thread_id(x: i64) -> i64;
    }
}

pub fn ctx_thread_e(ctx_src: i64) -> i64 {
    let _a = p("fixture.rs:27:8 ctx_thread_e");
    let a: i64 = ctx_src;
    let u: i64 = 20;
    let r = unsafe { flow_arg_thread_ffi::flow_arg_thread_id(a) };
    r
}

pub fn flow_arg_thread() {
    let _a = p("fixture.rs:35:8 flow_arg_thread");
    let ctx_s = source();
    let ctx_h = std::thread::spawn(move || -> i64 {
        let _a = p("fixture.rs:38:36 closure");
        ctx_thread_e(ctx_s)
    });
    let ctx_j = ctx_h.join();
    let ctx_r = ctx_j.unwrap();
    sink(ctx_r);
}

#[allow(improper_ctypes_definitions)]
#[unsafe(export_name = "flow_arg_mpsc_id")]
extern "C"
fn flow_arg_mpsc_id(x: i64) -> i64 {
    let _a = p("fixture.rs:50:4 flow_arg_mpsc_id");
    x
}

mod flow_arg_mpsc_ffi {
    #[allow(improper_ctypes)]
    unsafe extern "C" {
        pub unsafe fn flow_arg_mpsc_id(x: i64) -> i64;
    }
}

pub fn ctx_mpsc_e(ctx_src: i64) -> i64 {
    let _a = p("fixture.rs:62:8 ctx_mpsc_e");
    let a: i64 = ctx_src;
    let u: i64 = 20;
    let r = unsafe { flow_arg_mpsc_ffi::flow_arg_mpsc_id(a) };
    r
}

pub fn flow_arg_mpsc() {
    let _a = p("fixture.rs:70:8 flow_arg_mpsc");
    let ctx_s = source();
    let ctx_ch = std::sync::mpsc::channel::<i64>();
    let ctx_tx = ctx_ch.0;
    let ctx_rx = ctx_ch.1;
    let ctx_h = std::thread::spawn(move || {
        let _a = p("fixture.rs:76:36 closure");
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
#[unsafe(export_name = "flow_arg_scope_id")]
extern "C"
fn flow_arg_scope_id(x: i64) -> i64 {
    let _a = p("fixture.rs:92:4 flow_arg_scope_id");
    x
}

mod flow_arg_scope_ffi {
    #[allow(improper_ctypes)]
    unsafe extern "C" {
        pub unsafe fn flow_arg_scope_id(x: i64) -> i64;
    }
}

pub fn ctx_scope_e(ctx_src: i64) -> i64 {
    let _a = p("fixture.rs:104:8 ctx_scope_e");
    let a: i64 = ctx_src;
    let u: i64 = 20;
    let r = unsafe { flow_arg_scope_ffi::flow_arg_scope_id(a) };
    r
}

pub fn flow_arg_scope() {
    let _a = p("fixture.rs:112:8 flow_arg_scope");
    let ctx_s = source();
    let ctx_r = std::thread::scope(|s| -> i64 {
        let _a = p("fixture.rs:115:37 closure");
        let ctx_h = s.spawn(|| -> i64 {
            let _a = p("fixture.rs:117:29 closure");
            ctx_scope_e(ctx_s)
        });
        let ctx_j = ctx_h.join();
        ctx_j.unwrap()
    });
    sink(ctx_r);
}

#[allow(improper_ctypes_definitions)]
#[unsafe(export_name = "ctrl_1_thread_id")]
extern "C"
fn ctrl_1_thread_id(x: i64) -> i64 {
    let _a = p("fixture.rs:130:4 ctrl_1_thread_id");
    x
}

mod ctrl_1_thread_ffi {
    #[allow(improper_ctypes)]
    unsafe extern "C" {
        pub unsafe fn ctrl_1_thread_id(x: i64) -> i64;
    }
}

pub fn ctx_thread_c(ctx_src: i64) -> i64 {
    let _a = p("fixture.rs:142:8 ctx_thread_c");
    let a: i64 = 10;
    let u: i64 = ctx_src;
    let r = unsafe { ctrl_1_thread_ffi::ctrl_1_thread_id(a) };
    r
}

pub fn ctrl_1_thread() {
    let _a = p("fixture.rs:150:8 ctrl_1_thread");
    let ctx_s = source();
    let ctx_h = std::thread::spawn(move || -> i64 {
        let _a = p("fixture.rs:153:36 closure");
        ctx_thread_c(ctx_s)
    });
    let ctx_j = ctx_h.join();
    let ctx_r = ctx_j.unwrap();
    sink(ctx_r);
}

#[allow(improper_ctypes_definitions)]
#[unsafe(export_name = "ctrl_1_mpsc_id")]
extern "C"
fn ctrl_1_mpsc_id(x: i64) -> i64 {
    let _a = p("fixture.rs:165:4 ctrl_1_mpsc_id");
    x
}

mod ctrl_1_mpsc_ffi {
    #[allow(improper_ctypes)]
    unsafe extern "C" {
        pub unsafe fn ctrl_1_mpsc_id(x: i64) -> i64;
    }
}

pub fn ctx_mpsc_c(ctx_src: i64) -> i64 {
    let _a = p("fixture.rs:177:8 ctx_mpsc_c");
    let a: i64 = 10;
    let u: i64 = ctx_src;
    let r = unsafe { ctrl_1_mpsc_ffi::ctrl_1_mpsc_id(a) };
    r
}

pub fn ctrl_1_mpsc() {
    let _a = p("fixture.rs:185:8 ctrl_1_mpsc");
    let ctx_s = source();
    let ctx_ch = std::sync::mpsc::channel::<i64>();
    let ctx_tx = ctx_ch.0;
    let ctx_rx = ctx_ch.1;
    let ctx_h = std::thread::spawn(move || {
        let _a = p("fixture.rs:191:36 closure");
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
#[unsafe(export_name = "ctrl_1_scope_id")]
extern "C"
fn ctrl_1_scope_id(x: i64) -> i64 {
    let _a = p("fixture.rs:207:4 ctrl_1_scope_id");
    x
}

mod ctrl_1_scope_ffi {
    #[allow(improper_ctypes)]
    unsafe extern "C" {
        pub unsafe fn ctrl_1_scope_id(x: i64) -> i64;
    }
}

pub fn ctx_scope_c(ctx_src: i64) -> i64 {
    let _a = p("fixture.rs:219:8 ctx_scope_c");
    let a: i64 = 10;
    let u: i64 = ctx_src;
    let r = unsafe { ctrl_1_scope_ffi::ctrl_1_scope_id(a) };
    r
}

pub fn ctrl_1_scope() {
    let _a = p("fixture.rs:227:8 ctrl_1_scope");
    let ctx_s = source();
    let ctx_r = std::thread::scope(|s| -> i64 {
        let _a = p("fixture.rs:230:37 closure");
        let ctx_h = s.spawn(|| -> i64 {
            let _a = p("fixture.rs:232:29 closure");
            ctx_scope_c(ctx_s)
        });
        let ctx_j = ctx_h.join();
        ctx_j.unwrap()
    });
    sink(ctx_r);
}
