use crate::rt::{p, t};

pub fn fixture() {
    let _a = p("fixture.rs:3:8 fixture");
    t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{sink, sink_string, source, source_string};

#[allow(improper_ctypes_definitions)]
unsafe extern "C" fn flow_arg_thread_id(a: i64) -> i64 { a }

pub fn ctx_thread_e(ctx_src: i64) {
    let _a = p("fixture.rs:15:8 ctx_thread_e");
    let a: i64 = ctx_src;
    let u: i64 = 20;
    let r = unsafe { flow_arg_thread_id(a) };
    sink(r);
}

pub fn flow_arg_thread() {
    let _a = p("fixture.rs:23:8 flow_arg_thread");
    let ctx_s = source();
    let ctx_h = std::thread::spawn(move || {
        let _a = p("fixture.rs:26:36 closure");
        ctx_thread_e(ctx_s);
    });
    let ctx_r = ctx_h.join();
    ctx_r.unwrap();
}

#[allow(improper_ctypes_definitions)]
unsafe extern "C" fn flow_arg_mpsc_id(a: i64) -> i64 { a }

pub fn ctx_mpsc_e(ctx_src: i64) {
    let _a = p("fixture.rs:37:8 ctx_mpsc_e");
    let a: i64 = ctx_src;
    let u: i64 = 20;
    let r = unsafe { flow_arg_mpsc_id(a) };
    sink(r);
}

pub fn flow_arg_mpsc() {
    let _a = p("fixture.rs:45:8 flow_arg_mpsc");
    let ctx_s = source();
    let ctx_ch = std::sync::mpsc::channel::<i64>();
    let ctx_tx = ctx_ch.0;
    let ctx_rx = ctx_ch.1;
    let ctx_h = std::thread::spawn(move || {
        let _a = p("fixture.rs:51:36 closure");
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
unsafe extern "C" fn flow_arg_scope_id(a: i64) -> i64 { a }

pub fn ctx_scope_e(ctx_src: i64) {
    let _a = p("fixture.rs:66:8 ctx_scope_e");
    let a: i64 = ctx_src;
    let u: i64 = 20;
    let r = unsafe { flow_arg_scope_id(a) };
    sink(r);
}

pub fn flow_arg_scope() {
    let _a = p("fixture.rs:74:8 flow_arg_scope");
    let ctx_s = source();
    std::thread::scope(|s| {
        let _a = p("fixture.rs:77:25 closure");
        let ctx_h = s.spawn(|| {
            let _a = p("fixture.rs:79:29 closure");
            ctx_scope_e(ctx_s);
        });
        let ctx_r = ctx_h.join();
        ctx_r.unwrap();
    });
}

#[allow(improper_ctypes_definitions)]
unsafe extern "C" fn ctrl_1_thread_id(a: i64) -> i64 { a }

pub fn ctx_thread_c(ctx_src: i64) {
    let _a = p("fixture.rs:91:8 ctx_thread_c");
    let a: i64 = 10;
    let u: i64 = ctx_src;
    let r = unsafe { ctrl_1_thread_id(a) };
    sink(r);
}

pub fn ctrl_1_thread() {
    let _a = p("fixture.rs:99:8 ctrl_1_thread");
    let ctx_s = source();
    let ctx_h = std::thread::spawn(move || {
        let _a = p("fixture.rs:102:36 closure");
        ctx_thread_c(ctx_s);
    });
    let ctx_r = ctx_h.join();
    ctx_r.unwrap();
}

#[allow(improper_ctypes_definitions)]
unsafe extern "C" fn ctrl_1_mpsc_id(a: i64) -> i64 { a }

pub fn ctx_mpsc_c(ctx_src: i64) {
    let _a = p("fixture.rs:113:8 ctx_mpsc_c");
    let a: i64 = 10;
    let u: i64 = ctx_src;
    let r = unsafe { ctrl_1_mpsc_id(a) };
    sink(r);
}

pub fn ctrl_1_mpsc() {
    let _a = p("fixture.rs:121:8 ctrl_1_mpsc");
    let ctx_s = source();
    let ctx_ch = std::sync::mpsc::channel::<i64>();
    let ctx_tx = ctx_ch.0;
    let ctx_rx = ctx_ch.1;
    let ctx_h = std::thread::spawn(move || {
        let _a = p("fixture.rs:127:36 closure");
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
unsafe extern "C" fn ctrl_1_scope_id(a: i64) -> i64 { a }

pub fn ctx_scope_c(ctx_src: i64) {
    let _a = p("fixture.rs:142:8 ctx_scope_c");
    let a: i64 = 10;
    let u: i64 = ctx_src;
    let r = unsafe { ctrl_1_scope_id(a) };
    sink(r);
}

pub fn ctrl_1_scope() {
    let _a = p("fixture.rs:150:8 ctrl_1_scope");
    let ctx_s = source();
    std::thread::scope(|s| {
        let _a = p("fixture.rs:153:25 closure");
        let ctx_h = s.spawn(|| {
            let _a = p("fixture.rs:155:29 closure");
            ctx_scope_c(ctx_s);
        });
        let ctx_r = ctx_h.join();
        ctx_r.unwrap();
    });
}

#[allow(improper_ctypes_definitions)]
unsafe extern "C" fn flow_arg_string_thread_id(a: String) -> String { a }

pub fn ctx_thread_se(ctx_src: String) {
    let _a = p("fixture.rs:167:8 ctx_thread_se");
    let a: String = ctx_src;
    let u: String = "c20".to_string();
    let r = unsafe { flow_arg_string_thread_id(a) };
    sink_string(r);
}

pub fn flow_arg_string_thread() {
    let _a = p("fixture.rs:175:8 flow_arg_string_thread");
    let ctx_s = source_string();
    let ctx_h = std::thread::spawn(move || {
        let _a = p("fixture.rs:178:36 closure");
        ctx_thread_se(ctx_s);
    });
    let ctx_r = ctx_h.join();
    ctx_r.unwrap();
}

#[allow(improper_ctypes_definitions)]
unsafe extern "C" fn flow_arg_string_mpsc_id(a: String) -> String { a }

pub fn ctx_mpsc_se(ctx_src: String) {
    let _a = p("fixture.rs:189:8 ctx_mpsc_se");
    let a: String = ctx_src;
    let u: String = "c20".to_string();
    let r = unsafe { flow_arg_string_mpsc_id(a) };
    sink_string(r);
}

pub fn flow_arg_string_mpsc() {
    let _a = p("fixture.rs:197:8 flow_arg_string_mpsc");
    let ctx_s = source_string();
    let ctx_ch = std::sync::mpsc::channel::<String>();
    let ctx_tx = ctx_ch.0;
    let ctx_rx = ctx_ch.1;
    let ctx_h = std::thread::spawn(move || {
        let _a = p("fixture.rs:203:36 closure");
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
unsafe extern "C" fn flow_arg_string_scope_id(a: String) -> String { a }

pub fn ctx_scope_se(ctx_src: String) {
    let _a = p("fixture.rs:218:8 ctx_scope_se");
    let a: String = ctx_src;
    let u: String = "c20".to_string();
    let r = unsafe { flow_arg_string_scope_id(a) };
    sink_string(r);
}

pub fn flow_arg_string_scope() {
    let _a = p("fixture.rs:226:8 flow_arg_string_scope");
    let ctx_s = source_string();
    std::thread::scope(|s| {
        let _a = p("fixture.rs:229:25 closure");
        let ctx_h = s.spawn(|| {
            let _a = p("fixture.rs:231:29 closure");
            ctx_scope_se(ctx_s);
        });
        let ctx_r = ctx_h.join();
        ctx_r.unwrap();
    });
}

#[allow(improper_ctypes_definitions)]
unsafe extern "C" fn ctrl_2_thread_id(a: String) -> String { a }

pub fn ctx_thread_sc(ctx_src: String) {
    let _a = p("fixture.rs:243:8 ctx_thread_sc");
    let a: String = "c10".to_string();
    let u: String = ctx_src;
    let r = unsafe { ctrl_2_thread_id(a) };
    sink_string(r);
}

pub fn ctrl_2_thread() {
    let _a = p("fixture.rs:251:8 ctrl_2_thread");
    let ctx_s = source_string();
    let ctx_h = std::thread::spawn(move || {
        let _a = p("fixture.rs:254:36 closure");
        ctx_thread_sc(ctx_s);
    });
    let ctx_r = ctx_h.join();
    ctx_r.unwrap();
}

#[allow(improper_ctypes_definitions)]
unsafe extern "C" fn ctrl_2_mpsc_id(a: String) -> String { a }

pub fn ctx_mpsc_sc(ctx_src: String) {
    let _a = p("fixture.rs:265:8 ctx_mpsc_sc");
    let a: String = "c10".to_string();
    let u: String = ctx_src;
    let r = unsafe { ctrl_2_mpsc_id(a) };
    sink_string(r);
}

pub fn ctrl_2_mpsc() {
    let _a = p("fixture.rs:273:8 ctrl_2_mpsc");
    let ctx_s = source_string();
    let ctx_ch = std::sync::mpsc::channel::<String>();
    let ctx_tx = ctx_ch.0;
    let ctx_rx = ctx_ch.1;
    let ctx_h = std::thread::spawn(move || {
        let _a = p("fixture.rs:279:36 closure");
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
unsafe extern "C" fn ctrl_2_scope_id(a: String) -> String { a }

pub fn ctx_scope_sc(ctx_src: String) {
    let _a = p("fixture.rs:294:8 ctx_scope_sc");
    let a: String = "c10".to_string();
    let u: String = ctx_src;
    let r = unsafe { ctrl_2_scope_id(a) };
    sink_string(r);
}

pub fn ctrl_2_scope() {
    let _a = p("fixture.rs:302:8 ctrl_2_scope");
    let ctx_s = source_string();
    std::thread::scope(|s| {
        let _a = p("fixture.rs:305:25 closure");
        let ctx_h = s.spawn(|| {
            let _a = p("fixture.rs:307:29 closure");
            ctx_scope_sc(ctx_s);
        });
        let ctx_r = ctx_h.join();
        ctx_r.unwrap();
    });
}
