use crate::rt::{p, t};

pub fn fixture() {
    let _a = p("fixture.rs:3:8 fixture");
    t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{sink, sink_string, source, source_string};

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

pub fn ctx_thread_e(ctx_src: i64) {
    let _a = p("fixture.rs:27:8 ctx_thread_e");
    let a: i64 = ctx_src;
    let u: i64 = 20;
    let r = unsafe { flow_arg_thread_ffi::flow_arg_thread_id(a) };
    sink(r);
}

pub fn flow_arg_thread() {
    let _a = p("fixture.rs:35:8 flow_arg_thread");
    let ctx_s = source();
    let ctx_h = std::thread::spawn(move || {
        let _a = p("fixture.rs:38:36 closure");
        ctx_thread_e(ctx_s);
    });
    let ctx_r = ctx_h.join();
    ctx_r.unwrap();
}

#[allow(improper_ctypes_definitions)]
#[unsafe(export_name = "flow_arg_mpsc_id")]
extern "C"
fn flow_arg_mpsc_id(x: i64) -> i64 {
    let _a = p("fixture.rs:49:4 flow_arg_mpsc_id");
    x
}

mod flow_arg_mpsc_ffi {
    #[allow(improper_ctypes)]
    unsafe extern "C" {
        pub unsafe fn flow_arg_mpsc_id(x: i64) -> i64;
    }
}

pub fn ctx_mpsc_e(ctx_src: i64) {
    let _a = p("fixture.rs:61:8 ctx_mpsc_e");
    let a: i64 = ctx_src;
    let u: i64 = 20;
    let r = unsafe { flow_arg_mpsc_ffi::flow_arg_mpsc_id(a) };
    sink(r);
}

pub fn flow_arg_mpsc() {
    let _a = p("fixture.rs:69:8 flow_arg_mpsc");
    let ctx_s = source();
    let ctx_ch = std::sync::mpsc::channel::<i64>();
    let ctx_tx = ctx_ch.0;
    let ctx_rx = ctx_ch.1;
    let ctx_h = std::thread::spawn(move || {
        let _a = p("fixture.rs:75:36 closure");
        let ctx_sent = ctx_tx.send(ctx_s);
        ctx_sent.unwrap();
    });
    let ctx_got = ctx_rx.recv();
    let ctx_v = ctx_got.unwrap();
    let ctx_r = ctx_h.join();
    ctx_r.unwrap();
    ctx_mpsc_e(ctx_v);
}

#[allow(improper_ctypes_definitions)]
#[unsafe(export_name = "flow_arg_scope_id")]
extern "C"
fn flow_arg_scope_id(x: i64) -> i64 {
    let _a = p("fixture.rs:90:4 flow_arg_scope_id");
    x
}

mod flow_arg_scope_ffi {
    #[allow(improper_ctypes)]
    unsafe extern "C" {
        pub unsafe fn flow_arg_scope_id(x: i64) -> i64;
    }
}

pub fn ctx_scope_e(ctx_src: i64) {
    let _a = p("fixture.rs:102:8 ctx_scope_e");
    let a: i64 = ctx_src;
    let u: i64 = 20;
    let r = unsafe { flow_arg_scope_ffi::flow_arg_scope_id(a) };
    sink(r);
}

pub fn flow_arg_scope() {
    let _a = p("fixture.rs:110:8 flow_arg_scope");
    let ctx_s = source();
    std::thread::scope(|s| {
        let _a = p("fixture.rs:113:25 closure");
        let ctx_h = s.spawn(|| {
            let _a = p("fixture.rs:115:29 closure");
            ctx_scope_e(ctx_s);
        });
        let ctx_r = ctx_h.join();
        ctx_r.unwrap();
    });
}

#[allow(improper_ctypes_definitions)]
#[unsafe(export_name = "ctrl_1_thread_id")]
extern "C"
fn ctrl_1_thread_id(x: i64) -> i64 {
    let _a = p("fixture.rs:127:4 ctrl_1_thread_id");
    x
}

mod ctrl_1_thread_ffi {
    #[allow(improper_ctypes)]
    unsafe extern "C" {
        pub unsafe fn ctrl_1_thread_id(x: i64) -> i64;
    }
}

pub fn ctx_thread_c(ctx_src: i64) {
    let _a = p("fixture.rs:139:8 ctx_thread_c");
    let a: i64 = 10;
    let u: i64 = ctx_src;
    let r = unsafe { ctrl_1_thread_ffi::ctrl_1_thread_id(a) };
    sink(r);
}

pub fn ctrl_1_thread() {
    let _a = p("fixture.rs:147:8 ctrl_1_thread");
    let ctx_s = source();
    let ctx_h = std::thread::spawn(move || {
        let _a = p("fixture.rs:150:36 closure");
        ctx_thread_c(ctx_s);
    });
    let ctx_r = ctx_h.join();
    ctx_r.unwrap();
}

#[allow(improper_ctypes_definitions)]
#[unsafe(export_name = "ctrl_1_mpsc_id")]
extern "C"
fn ctrl_1_mpsc_id(x: i64) -> i64 {
    let _a = p("fixture.rs:161:4 ctrl_1_mpsc_id");
    x
}

mod ctrl_1_mpsc_ffi {
    #[allow(improper_ctypes)]
    unsafe extern "C" {
        pub unsafe fn ctrl_1_mpsc_id(x: i64) -> i64;
    }
}

pub fn ctx_mpsc_c(ctx_src: i64) {
    let _a = p("fixture.rs:173:8 ctx_mpsc_c");
    let a: i64 = 10;
    let u: i64 = ctx_src;
    let r = unsafe { ctrl_1_mpsc_ffi::ctrl_1_mpsc_id(a) };
    sink(r);
}

pub fn ctrl_1_mpsc() {
    let _a = p("fixture.rs:181:8 ctrl_1_mpsc");
    let ctx_s = source();
    let ctx_ch = std::sync::mpsc::channel::<i64>();
    let ctx_tx = ctx_ch.0;
    let ctx_rx = ctx_ch.1;
    let ctx_h = std::thread::spawn(move || {
        let _a = p("fixture.rs:187:36 closure");
        let ctx_sent = ctx_tx.send(ctx_s);
        ctx_sent.unwrap();
    });
    let ctx_got = ctx_rx.recv();
    let ctx_v = ctx_got.unwrap();
    let ctx_r = ctx_h.join();
    ctx_r.unwrap();
    ctx_mpsc_c(ctx_v);
}

#[allow(improper_ctypes_definitions)]
#[unsafe(export_name = "ctrl_1_scope_id")]
extern "C"
fn ctrl_1_scope_id(x: i64) -> i64 {
    let _a = p("fixture.rs:202:4 ctrl_1_scope_id");
    x
}

mod ctrl_1_scope_ffi {
    #[allow(improper_ctypes)]
    unsafe extern "C" {
        pub unsafe fn ctrl_1_scope_id(x: i64) -> i64;
    }
}

pub fn ctx_scope_c(ctx_src: i64) {
    let _a = p("fixture.rs:214:8 ctx_scope_c");
    let a: i64 = 10;
    let u: i64 = ctx_src;
    let r = unsafe { ctrl_1_scope_ffi::ctrl_1_scope_id(a) };
    sink(r);
}

pub fn ctrl_1_scope() {
    let _a = p("fixture.rs:222:8 ctrl_1_scope");
    let ctx_s = source();
    std::thread::scope(|s| {
        let _a = p("fixture.rs:225:25 closure");
        let ctx_h = s.spawn(|| {
            let _a = p("fixture.rs:227:29 closure");
            ctx_scope_c(ctx_s);
        });
        let ctx_r = ctx_h.join();
        ctx_r.unwrap();
    });
}

#[allow(improper_ctypes_definitions)]
#[unsafe(export_name = "flow_arg_string_thread_id")]
extern "C"
fn flow_arg_string_thread_id(x: String) -> String {
    let _a = p("fixture.rs:239:4 flow_arg_string_thread_id");
    x
}

mod flow_arg_string_thread_ffi {
    #[allow(improper_ctypes)]
    unsafe extern "C" {
        pub unsafe fn flow_arg_string_thread_id(x: String) -> String;
    }
}

pub fn ctx_thread_se(ctx_src: String) {
    let _a = p("fixture.rs:251:8 ctx_thread_se");
    let a: String = ctx_src;
    let u: String = "c20".to_string();
    let r = unsafe { flow_arg_string_thread_ffi::flow_arg_string_thread_id(a) };
    sink_string(r);
}

pub fn flow_arg_string_thread() {
    let _a = p("fixture.rs:259:8 flow_arg_string_thread");
    let ctx_s = source_string();
    let ctx_h = std::thread::spawn(move || {
        let _a = p("fixture.rs:262:36 closure");
        ctx_thread_se(ctx_s);
    });
    let ctx_r = ctx_h.join();
    ctx_r.unwrap();
}

#[allow(improper_ctypes_definitions)]
#[unsafe(export_name = "flow_arg_string_mpsc_id")]
extern "C"
fn flow_arg_string_mpsc_id(x: String) -> String {
    let _a = p("fixture.rs:273:4 flow_arg_string_mpsc_id");
    x
}

mod flow_arg_string_mpsc_ffi {
    #[allow(improper_ctypes)]
    unsafe extern "C" {
        pub unsafe fn flow_arg_string_mpsc_id(x: String) -> String;
    }
}

pub fn ctx_mpsc_se(ctx_src: String) {
    let _a = p("fixture.rs:285:8 ctx_mpsc_se");
    let a: String = ctx_src;
    let u: String = "c20".to_string();
    let r = unsafe { flow_arg_string_mpsc_ffi::flow_arg_string_mpsc_id(a) };
    sink_string(r);
}

pub fn flow_arg_string_mpsc() {
    let _a = p("fixture.rs:293:8 flow_arg_string_mpsc");
    let ctx_s = source_string();
    let ctx_ch = std::sync::mpsc::channel::<String>();
    let ctx_tx = ctx_ch.0;
    let ctx_rx = ctx_ch.1;
    let ctx_h = std::thread::spawn(move || {
        let _a = p("fixture.rs:299:36 closure");
        let ctx_sent = ctx_tx.send(ctx_s);
        ctx_sent.unwrap();
    });
    let ctx_got = ctx_rx.recv();
    let ctx_v = ctx_got.unwrap();
    let ctx_r = ctx_h.join();
    ctx_r.unwrap();
    ctx_mpsc_se(ctx_v);
}

#[allow(improper_ctypes_definitions)]
#[unsafe(export_name = "flow_arg_string_scope_id")]
extern "C"
fn flow_arg_string_scope_id(x: String) -> String {
    let _a = p("fixture.rs:314:4 flow_arg_string_scope_id");
    x
}

mod flow_arg_string_scope_ffi {
    #[allow(improper_ctypes)]
    unsafe extern "C" {
        pub unsafe fn flow_arg_string_scope_id(x: String) -> String;
    }
}

pub fn ctx_scope_se(ctx_src: String) {
    let _a = p("fixture.rs:326:8 ctx_scope_se");
    let a: String = ctx_src;
    let u: String = "c20".to_string();
    let r = unsafe { flow_arg_string_scope_ffi::flow_arg_string_scope_id(a) };
    sink_string(r);
}

pub fn flow_arg_string_scope() {
    let _a = p("fixture.rs:334:8 flow_arg_string_scope");
    let ctx_s = source_string();
    std::thread::scope(|s| {
        let _a = p("fixture.rs:337:25 closure");
        let ctx_h = s.spawn(|| {
            let _a = p("fixture.rs:339:29 closure");
            ctx_scope_se(ctx_s);
        });
        let ctx_r = ctx_h.join();
        ctx_r.unwrap();
    });
}

#[allow(improper_ctypes_definitions)]
#[unsafe(export_name = "ctrl_2_thread_id")]
extern "C"
fn ctrl_2_thread_id(x: String) -> String {
    let _a = p("fixture.rs:351:4 ctrl_2_thread_id");
    x
}

mod ctrl_2_thread_ffi {
    #[allow(improper_ctypes)]
    unsafe extern "C" {
        pub unsafe fn ctrl_2_thread_id(x: String) -> String;
    }
}

pub fn ctx_thread_sc(ctx_src: String) {
    let _a = p("fixture.rs:363:8 ctx_thread_sc");
    let a: String = "c10".to_string();
    let u: String = ctx_src;
    let r = unsafe { ctrl_2_thread_ffi::ctrl_2_thread_id(a) };
    sink_string(r);
}

pub fn ctrl_2_thread() {
    let _a = p("fixture.rs:371:8 ctrl_2_thread");
    let ctx_s = source_string();
    let ctx_h = std::thread::spawn(move || {
        let _a = p("fixture.rs:374:36 closure");
        ctx_thread_sc(ctx_s);
    });
    let ctx_r = ctx_h.join();
    ctx_r.unwrap();
}

#[allow(improper_ctypes_definitions)]
#[unsafe(export_name = "ctrl_2_mpsc_id")]
extern "C"
fn ctrl_2_mpsc_id(x: String) -> String {
    let _a = p("fixture.rs:385:4 ctrl_2_mpsc_id");
    x
}

mod ctrl_2_mpsc_ffi {
    #[allow(improper_ctypes)]
    unsafe extern "C" {
        pub unsafe fn ctrl_2_mpsc_id(x: String) -> String;
    }
}

pub fn ctx_mpsc_sc(ctx_src: String) {
    let _a = p("fixture.rs:397:8 ctx_mpsc_sc");
    let a: String = "c10".to_string();
    let u: String = ctx_src;
    let r = unsafe { ctrl_2_mpsc_ffi::ctrl_2_mpsc_id(a) };
    sink_string(r);
}

pub fn ctrl_2_mpsc() {
    let _a = p("fixture.rs:405:8 ctrl_2_mpsc");
    let ctx_s = source_string();
    let ctx_ch = std::sync::mpsc::channel::<String>();
    let ctx_tx = ctx_ch.0;
    let ctx_rx = ctx_ch.1;
    let ctx_h = std::thread::spawn(move || {
        let _a = p("fixture.rs:411:36 closure");
        let ctx_sent = ctx_tx.send(ctx_s);
        ctx_sent.unwrap();
    });
    let ctx_got = ctx_rx.recv();
    let ctx_v = ctx_got.unwrap();
    let ctx_r = ctx_h.join();
    ctx_r.unwrap();
    ctx_mpsc_sc(ctx_v);
}

#[allow(improper_ctypes_definitions)]
#[unsafe(export_name = "ctrl_2_scope_id")]
extern "C"
fn ctrl_2_scope_id(x: String) -> String {
    let _a = p("fixture.rs:426:4 ctrl_2_scope_id");
    x
}

mod ctrl_2_scope_ffi {
    #[allow(improper_ctypes)]
    unsafe extern "C" {
        pub unsafe fn ctrl_2_scope_id(x: String) -> String;
    }
}

pub fn ctx_scope_sc(ctx_src: String) {
    let _a = p("fixture.rs:438:8 ctx_scope_sc");
    let a: String = "c10".to_string();
    let u: String = ctx_src;
    let r = unsafe { ctrl_2_scope_ffi::ctrl_2_scope_id(a) };
    sink_string(r);
}

pub fn ctrl_2_scope() {
    let _a = p("fixture.rs:446:8 ctrl_2_scope");
    let ctx_s = source_string();
    std::thread::scope(|s| {
        let _a = p("fixture.rs:449:25 closure");
        let ctx_h = s.spawn(|| {
            let _a = p("fixture.rs:451:29 closure");
            ctx_scope_sc(ctx_s);
        });
        let ctx_r = ctx_h.join();
        ctx_r.unwrap();
    });
}
