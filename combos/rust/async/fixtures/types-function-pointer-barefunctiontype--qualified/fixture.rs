use crate::rt::{p, t};

pub fn fixture() {
    let _a = p("fixture.rs:3:8 fixture");
    t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{sink, sink_string, source, source_string};

#[allow(improper_ctypes_definitions)]
extern "C" fn flow_arg_thread_ext(x: i64) -> i64 { x }

pub fn ctx_thread_e(ctx_src: i64) {
    let _a = p("fixture.rs:15:8 ctx_thread_e");
    let a: i64 = ctx_src;
    let u: i64 = 20;
    #[allow(improper_ctypes_definitions)]
    let f: unsafe extern "C" fn(i64) -> i64 = flow_arg_thread_ext;
    let r = unsafe { f(a) };
    sink(r);
}

pub fn flow_arg_thread() {
    let _a = p("fixture.rs:25:8 flow_arg_thread");
    let ctx_s = source();
    let ctx_h = std::thread::spawn(move || {
        let _a = p("fixture.rs:28:36 closure");
        ctx_thread_e(ctx_s);
    });
    let ctx_r = ctx_h.join();
    ctx_r.unwrap();
}

#[allow(improper_ctypes_definitions)]
extern "C" fn flow_arg_mpsc_ext(x: i64) -> i64 { x }

pub fn ctx_mpsc_e(ctx_src: i64) {
    let _a = p("fixture.rs:39:8 ctx_mpsc_e");
    let a: i64 = ctx_src;
    let u: i64 = 20;
    #[allow(improper_ctypes_definitions)]
    let f: unsafe extern "C" fn(i64) -> i64 = flow_arg_mpsc_ext;
    let r = unsafe { f(a) };
    sink(r);
}

pub fn flow_arg_mpsc() {
    let _a = p("fixture.rs:49:8 flow_arg_mpsc");
    let ctx_s = source();
    let ctx_ch = std::sync::mpsc::channel::<i64>();
    let ctx_tx = ctx_ch.0;
    let ctx_rx = ctx_ch.1;
    let ctx_h = std::thread::spawn(move || {
        let _a = p("fixture.rs:55:36 closure");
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
extern "C" fn flow_arg_scope_ext(x: i64) -> i64 { x }

pub fn ctx_scope_e(ctx_src: i64) {
    let _a = p("fixture.rs:70:8 ctx_scope_e");
    let a: i64 = ctx_src;
    let u: i64 = 20;
    #[allow(improper_ctypes_definitions)]
    let f: unsafe extern "C" fn(i64) -> i64 = flow_arg_scope_ext;
    let r = unsafe { f(a) };
    sink(r);
}

pub fn flow_arg_scope() {
    let _a = p("fixture.rs:80:8 flow_arg_scope");
    let ctx_s = source();
    std::thread::scope(|s| {
        let _a = p("fixture.rs:83:25 closure");
        let ctx_h = s.spawn(|| {
            let _a = p("fixture.rs:85:29 closure");
            ctx_scope_e(ctx_s);
        });
        let ctx_r = ctx_h.join();
        ctx_r.unwrap();
    });
}

#[allow(improper_ctypes_definitions)]
extern "C" fn ctrl_1_thread_ext(x: i64) -> i64 { x }

pub fn ctx_thread_c(ctx_src: i64) {
    let _a = p("fixture.rs:97:8 ctx_thread_c");
    let a: i64 = 10;
    let u: i64 = ctx_src;
    #[allow(improper_ctypes_definitions)]
    let f: unsafe extern "C" fn(i64) -> i64 = ctrl_1_thread_ext;
    let r = unsafe { f(a) };
    sink(r);
}

pub fn ctrl_1_thread() {
    let _a = p("fixture.rs:107:8 ctrl_1_thread");
    let ctx_s = source();
    let ctx_h = std::thread::spawn(move || {
        let _a = p("fixture.rs:110:36 closure");
        ctx_thread_c(ctx_s);
    });
    let ctx_r = ctx_h.join();
    ctx_r.unwrap();
}

#[allow(improper_ctypes_definitions)]
extern "C" fn ctrl_1_mpsc_ext(x: i64) -> i64 { x }

pub fn ctx_mpsc_c(ctx_src: i64) {
    let _a = p("fixture.rs:121:8 ctx_mpsc_c");
    let a: i64 = 10;
    let u: i64 = ctx_src;
    #[allow(improper_ctypes_definitions)]
    let f: unsafe extern "C" fn(i64) -> i64 = ctrl_1_mpsc_ext;
    let r = unsafe { f(a) };
    sink(r);
}

pub fn ctrl_1_mpsc() {
    let _a = p("fixture.rs:131:8 ctrl_1_mpsc");
    let ctx_s = source();
    let ctx_ch = std::sync::mpsc::channel::<i64>();
    let ctx_tx = ctx_ch.0;
    let ctx_rx = ctx_ch.1;
    let ctx_h = std::thread::spawn(move || {
        let _a = p("fixture.rs:137:36 closure");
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
extern "C" fn ctrl_1_scope_ext(x: i64) -> i64 { x }

pub fn ctx_scope_c(ctx_src: i64) {
    let _a = p("fixture.rs:152:8 ctx_scope_c");
    let a: i64 = 10;
    let u: i64 = ctx_src;
    #[allow(improper_ctypes_definitions)]
    let f: unsafe extern "C" fn(i64) -> i64 = ctrl_1_scope_ext;
    let r = unsafe { f(a) };
    sink(r);
}

pub fn ctrl_1_scope() {
    let _a = p("fixture.rs:162:8 ctrl_1_scope");
    let ctx_s = source();
    std::thread::scope(|s| {
        let _a = p("fixture.rs:165:25 closure");
        let ctx_h = s.spawn(|| {
            let _a = p("fixture.rs:167:29 closure");
            ctx_scope_c(ctx_s);
        });
        let ctx_r = ctx_h.join();
        ctx_r.unwrap();
    });
}

#[allow(improper_ctypes_definitions)]
extern "C" fn flow_arg_string_thread_ext(x: String) -> String { x }

pub fn ctx_thread_se(ctx_src: String) {
    let _a = p("fixture.rs:179:8 ctx_thread_se");
    let a: String = ctx_src;
    let u: String = "c20".to_string();
    #[allow(improper_ctypes_definitions)]
    let f: unsafe extern "C" fn(String) -> String = flow_arg_string_thread_ext;
    let r = unsafe { f(a) };
    sink_string(r);
}

pub fn flow_arg_string_thread() {
    let _a = p("fixture.rs:189:8 flow_arg_string_thread");
    let ctx_s = source_string();
    let ctx_h = std::thread::spawn(move || {
        let _a = p("fixture.rs:192:36 closure");
        ctx_thread_se(ctx_s);
    });
    let ctx_r = ctx_h.join();
    ctx_r.unwrap();
}

#[allow(improper_ctypes_definitions)]
extern "C" fn flow_arg_string_mpsc_ext(x: String) -> String { x }

pub fn ctx_mpsc_se(ctx_src: String) {
    let _a = p("fixture.rs:203:8 ctx_mpsc_se");
    let a: String = ctx_src;
    let u: String = "c20".to_string();
    #[allow(improper_ctypes_definitions)]
    let f: unsafe extern "C" fn(String) -> String = flow_arg_string_mpsc_ext;
    let r = unsafe { f(a) };
    sink_string(r);
}

pub fn flow_arg_string_mpsc() {
    let _a = p("fixture.rs:213:8 flow_arg_string_mpsc");
    let ctx_s = source_string();
    let ctx_ch = std::sync::mpsc::channel::<String>();
    let ctx_tx = ctx_ch.0;
    let ctx_rx = ctx_ch.1;
    let ctx_h = std::thread::spawn(move || {
        let _a = p("fixture.rs:219:36 closure");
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
extern "C" fn flow_arg_string_scope_ext(x: String) -> String { x }

pub fn ctx_scope_se(ctx_src: String) {
    let _a = p("fixture.rs:234:8 ctx_scope_se");
    let a: String = ctx_src;
    let u: String = "c20".to_string();
    #[allow(improper_ctypes_definitions)]
    let f: unsafe extern "C" fn(String) -> String = flow_arg_string_scope_ext;
    let r = unsafe { f(a) };
    sink_string(r);
}

pub fn flow_arg_string_scope() {
    let _a = p("fixture.rs:244:8 flow_arg_string_scope");
    let ctx_s = source_string();
    std::thread::scope(|s| {
        let _a = p("fixture.rs:247:25 closure");
        let ctx_h = s.spawn(|| {
            let _a = p("fixture.rs:249:29 closure");
            ctx_scope_se(ctx_s);
        });
        let ctx_r = ctx_h.join();
        ctx_r.unwrap();
    });
}

#[allow(improper_ctypes_definitions)]
extern "C" fn ctrl_2_thread_ext(x: String) -> String { x }

pub fn ctx_thread_sc(ctx_src: String) {
    let _a = p("fixture.rs:261:8 ctx_thread_sc");
    let a: String = "c10".to_string();
    let u: String = ctx_src;
    #[allow(improper_ctypes_definitions)]
    let f: unsafe extern "C" fn(String) -> String = ctrl_2_thread_ext;
    let r = unsafe { f(a) };
    sink_string(r);
}

pub fn ctrl_2_thread() {
    let _a = p("fixture.rs:271:8 ctrl_2_thread");
    let ctx_s = source_string();
    let ctx_h = std::thread::spawn(move || {
        let _a = p("fixture.rs:274:36 closure");
        ctx_thread_sc(ctx_s);
    });
    let ctx_r = ctx_h.join();
    ctx_r.unwrap();
}

#[allow(improper_ctypes_definitions)]
extern "C" fn ctrl_2_mpsc_ext(x: String) -> String { x }

pub fn ctx_mpsc_sc(ctx_src: String) {
    let _a = p("fixture.rs:285:8 ctx_mpsc_sc");
    let a: String = "c10".to_string();
    let u: String = ctx_src;
    #[allow(improper_ctypes_definitions)]
    let f: unsafe extern "C" fn(String) -> String = ctrl_2_mpsc_ext;
    let r = unsafe { f(a) };
    sink_string(r);
}

pub fn ctrl_2_mpsc() {
    let _a = p("fixture.rs:295:8 ctrl_2_mpsc");
    let ctx_s = source_string();
    let ctx_ch = std::sync::mpsc::channel::<String>();
    let ctx_tx = ctx_ch.0;
    let ctx_rx = ctx_ch.1;
    let ctx_h = std::thread::spawn(move || {
        let _a = p("fixture.rs:301:36 closure");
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
extern "C" fn ctrl_2_scope_ext(x: String) -> String { x }

pub fn ctx_scope_sc(ctx_src: String) {
    let _a = p("fixture.rs:316:8 ctx_scope_sc");
    let a: String = "c10".to_string();
    let u: String = ctx_src;
    #[allow(improper_ctypes_definitions)]
    let f: unsafe extern "C" fn(String) -> String = ctrl_2_scope_ext;
    let r = unsafe { f(a) };
    sink_string(r);
}

pub fn ctrl_2_scope() {
    let _a = p("fixture.rs:326:8 ctrl_2_scope");
    let ctx_s = source_string();
    std::thread::scope(|s| {
        let _a = p("fixture.rs:329:25 closure");
        let ctx_h = s.spawn(|| {
            let _a = p("fixture.rs:331:29 closure");
            ctx_scope_sc(ctx_s);
        });
        let ctx_r = ctx_h.join();
        ctx_r.unwrap();
    });
}
