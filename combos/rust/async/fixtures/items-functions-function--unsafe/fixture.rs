use crate::rt::{p, t};

pub fn fixture() {
    let _a = p("fixture.rs:3:8 fixture");
    t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{sink, sink_string, source, source_string};

unsafe fn flow_arg_thread_id(a: i64) -> i64 { a }

pub fn ctx_thread_e(ctx_src: i64) {
    let _a = p("fixture.rs:14:8 ctx_thread_e");
    let a: i64 = ctx_src;
    let u: i64 = 20;
    let r = unsafe { flow_arg_thread_id(a) };
    sink(r);
}

pub fn flow_arg_thread() {
    let _a = p("fixture.rs:22:8 flow_arg_thread");
    let ctx_s = source();
    let ctx_h = std::thread::spawn(move || {
        let _a = p("fixture.rs:25:36 closure");
        ctx_thread_e(ctx_s);
    });
    let ctx_r = ctx_h.join();
    ctx_r.unwrap();
}

unsafe fn flow_arg_mpsc_id(a: i64) -> i64 { a }

pub fn ctx_mpsc_e(ctx_src: i64) {
    let _a = p("fixture.rs:35:8 ctx_mpsc_e");
    let a: i64 = ctx_src;
    let u: i64 = 20;
    let r = unsafe { flow_arg_mpsc_id(a) };
    sink(r);
}

pub fn flow_arg_mpsc() {
    let _a = p("fixture.rs:43:8 flow_arg_mpsc");
    let ctx_s = source();
    let ctx_ch = std::sync::mpsc::channel::<i64>();
    let ctx_tx = ctx_ch.0;
    let ctx_rx = ctx_ch.1;
    let ctx_h = std::thread::spawn(move || {
        let _a = p("fixture.rs:49:36 closure");
        let ctx_sent = ctx_tx.send(ctx_s);
        ctx_sent.unwrap();
    });
    let ctx_got = ctx_rx.recv();
    let ctx_v = ctx_got.unwrap();
    let ctx_r = ctx_h.join();
    ctx_r.unwrap();
    ctx_mpsc_e(ctx_v);
}

unsafe fn flow_arg_scope_id(a: i64) -> i64 { a }

pub fn ctx_scope_e(ctx_src: i64) {
    let _a = p("fixture.rs:63:8 ctx_scope_e");
    let a: i64 = ctx_src;
    let u: i64 = 20;
    let r = unsafe { flow_arg_scope_id(a) };
    sink(r);
}

pub fn flow_arg_scope() {
    let _a = p("fixture.rs:71:8 flow_arg_scope");
    let ctx_s = source();
    std::thread::scope(|s| {
        let _a = p("fixture.rs:74:25 closure");
        let ctx_h = s.spawn(|| {
            let _a = p("fixture.rs:76:29 closure");
            ctx_scope_e(ctx_s);
        });
        let ctx_r = ctx_h.join();
        ctx_r.unwrap();
    });
}

unsafe fn ctrl_1_thread_id(a: i64) -> i64 { a }

pub fn ctx_thread_c(ctx_src: i64) {
    let _a = p("fixture.rs:87:8 ctx_thread_c");
    let a: i64 = 10;
    let u: i64 = ctx_src;
    let r = unsafe { ctrl_1_thread_id(a) };
    sink(r);
}

pub fn ctrl_1_thread() {
    let _a = p("fixture.rs:95:8 ctrl_1_thread");
    let ctx_s = source();
    let ctx_h = std::thread::spawn(move || {
        let _a = p("fixture.rs:98:36 closure");
        ctx_thread_c(ctx_s);
    });
    let ctx_r = ctx_h.join();
    ctx_r.unwrap();
}

unsafe fn ctrl_1_mpsc_id(a: i64) -> i64 { a }

pub fn ctx_mpsc_c(ctx_src: i64) {
    let _a = p("fixture.rs:108:8 ctx_mpsc_c");
    let a: i64 = 10;
    let u: i64 = ctx_src;
    let r = unsafe { ctrl_1_mpsc_id(a) };
    sink(r);
}

pub fn ctrl_1_mpsc() {
    let _a = p("fixture.rs:116:8 ctrl_1_mpsc");
    let ctx_s = source();
    let ctx_ch = std::sync::mpsc::channel::<i64>();
    let ctx_tx = ctx_ch.0;
    let ctx_rx = ctx_ch.1;
    let ctx_h = std::thread::spawn(move || {
        let _a = p("fixture.rs:122:36 closure");
        let ctx_sent = ctx_tx.send(ctx_s);
        ctx_sent.unwrap();
    });
    let ctx_got = ctx_rx.recv();
    let ctx_v = ctx_got.unwrap();
    let ctx_r = ctx_h.join();
    ctx_r.unwrap();
    ctx_mpsc_c(ctx_v);
}

unsafe fn ctrl_1_scope_id(a: i64) -> i64 { a }

pub fn ctx_scope_c(ctx_src: i64) {
    let _a = p("fixture.rs:136:8 ctx_scope_c");
    let a: i64 = 10;
    let u: i64 = ctx_src;
    let r = unsafe { ctrl_1_scope_id(a) };
    sink(r);
}

pub fn ctrl_1_scope() {
    let _a = p("fixture.rs:144:8 ctrl_1_scope");
    let ctx_s = source();
    std::thread::scope(|s| {
        let _a = p("fixture.rs:147:25 closure");
        let ctx_h = s.spawn(|| {
            let _a = p("fixture.rs:149:29 closure");
            ctx_scope_c(ctx_s);
        });
        let ctx_r = ctx_h.join();
        ctx_r.unwrap();
    });
}

unsafe fn flow_arg_string_thread_id(a: String) -> String { a }

pub fn ctx_thread_se(ctx_src: String) {
    let _a = p("fixture.rs:160:8 ctx_thread_se");
    let a: String = ctx_src;
    let u: String = "c20".to_string();
    let r = unsafe { flow_arg_string_thread_id(a) };
    sink_string(r);
}

pub fn flow_arg_string_thread() {
    let _a = p("fixture.rs:168:8 flow_arg_string_thread");
    let ctx_s = source_string();
    let ctx_h = std::thread::spawn(move || {
        let _a = p("fixture.rs:171:36 closure");
        ctx_thread_se(ctx_s);
    });
    let ctx_r = ctx_h.join();
    ctx_r.unwrap();
}

unsafe fn flow_arg_string_mpsc_id(a: String) -> String { a }

pub fn ctx_mpsc_se(ctx_src: String) {
    let _a = p("fixture.rs:181:8 ctx_mpsc_se");
    let a: String = ctx_src;
    let u: String = "c20".to_string();
    let r = unsafe { flow_arg_string_mpsc_id(a) };
    sink_string(r);
}

pub fn flow_arg_string_mpsc() {
    let _a = p("fixture.rs:189:8 flow_arg_string_mpsc");
    let ctx_s = source_string();
    let ctx_ch = std::sync::mpsc::channel::<String>();
    let ctx_tx = ctx_ch.0;
    let ctx_rx = ctx_ch.1;
    let ctx_h = std::thread::spawn(move || {
        let _a = p("fixture.rs:195:36 closure");
        let ctx_sent = ctx_tx.send(ctx_s);
        ctx_sent.unwrap();
    });
    let ctx_got = ctx_rx.recv();
    let ctx_v = ctx_got.unwrap();
    let ctx_r = ctx_h.join();
    ctx_r.unwrap();
    ctx_mpsc_se(ctx_v);
}

unsafe fn flow_arg_string_scope_id(a: String) -> String { a }

pub fn ctx_scope_se(ctx_src: String) {
    let _a = p("fixture.rs:209:8 ctx_scope_se");
    let a: String = ctx_src;
    let u: String = "c20".to_string();
    let r = unsafe { flow_arg_string_scope_id(a) };
    sink_string(r);
}

pub fn flow_arg_string_scope() {
    let _a = p("fixture.rs:217:8 flow_arg_string_scope");
    let ctx_s = source_string();
    std::thread::scope(|s| {
        let _a = p("fixture.rs:220:25 closure");
        let ctx_h = s.spawn(|| {
            let _a = p("fixture.rs:222:29 closure");
            ctx_scope_se(ctx_s);
        });
        let ctx_r = ctx_h.join();
        ctx_r.unwrap();
    });
}

unsafe fn ctrl_2_thread_id(a: String) -> String { a }

pub fn ctx_thread_sc(ctx_src: String) {
    let _a = p("fixture.rs:233:8 ctx_thread_sc");
    let a: String = "c10".to_string();
    let u: String = ctx_src;
    let r = unsafe { ctrl_2_thread_id(a) };
    sink_string(r);
}

pub fn ctrl_2_thread() {
    let _a = p("fixture.rs:241:8 ctrl_2_thread");
    let ctx_s = source_string();
    let ctx_h = std::thread::spawn(move || {
        let _a = p("fixture.rs:244:36 closure");
        ctx_thread_sc(ctx_s);
    });
    let ctx_r = ctx_h.join();
    ctx_r.unwrap();
}

unsafe fn ctrl_2_mpsc_id(a: String) -> String { a }

pub fn ctx_mpsc_sc(ctx_src: String) {
    let _a = p("fixture.rs:254:8 ctx_mpsc_sc");
    let a: String = "c10".to_string();
    let u: String = ctx_src;
    let r = unsafe { ctrl_2_mpsc_id(a) };
    sink_string(r);
}

pub fn ctrl_2_mpsc() {
    let _a = p("fixture.rs:262:8 ctrl_2_mpsc");
    let ctx_s = source_string();
    let ctx_ch = std::sync::mpsc::channel::<String>();
    let ctx_tx = ctx_ch.0;
    let ctx_rx = ctx_ch.1;
    let ctx_h = std::thread::spawn(move || {
        let _a = p("fixture.rs:268:36 closure");
        let ctx_sent = ctx_tx.send(ctx_s);
        ctx_sent.unwrap();
    });
    let ctx_got = ctx_rx.recv();
    let ctx_v = ctx_got.unwrap();
    let ctx_r = ctx_h.join();
    ctx_r.unwrap();
    ctx_mpsc_sc(ctx_v);
}

unsafe fn ctrl_2_scope_id(a: String) -> String { a }

pub fn ctx_scope_sc(ctx_src: String) {
    let _a = p("fixture.rs:282:8 ctx_scope_sc");
    let a: String = "c10".to_string();
    let u: String = ctx_src;
    let r = unsafe { ctrl_2_scope_id(a) };
    sink_string(r);
}

pub fn ctrl_2_scope() {
    let _a = p("fixture.rs:290:8 ctrl_2_scope");
    let ctx_s = source_string();
    std::thread::scope(|s| {
        let _a = p("fixture.rs:293:25 closure");
        let ctx_h = s.spawn(|| {
            let _a = p("fixture.rs:295:29 closure");
            ctx_scope_sc(ctx_s);
        });
        let ctx_r = ctx_h.join();
        ctx_r.unwrap();
    });
}
