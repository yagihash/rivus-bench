use crate::rt::{p, t};

pub fn fixture() {
    let _a = p("fixture.rs:3:8 fixture");
    t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{sink, sink_string, source, source_string};

pub fn ctx_thread_e(ctx_src: i64) {
    let _a = p("fixture.rs:12:8 ctx_thread_e");
    let x: i64 = ctx_src;
    let _k = 20;
    let r = &x;
    sink(r.clone());
}

pub fn flow_read_thread() {
    let _a = p("fixture.rs:20:8 flow_read_thread");
    let ctx_s = source();
    let ctx_h = std::thread::spawn(move || {
        let _a = p("fixture.rs:23:36 closure");
        ctx_thread_e(ctx_s);
    });
    let ctx_r = ctx_h.join();
    ctx_r.unwrap();
}

pub fn ctx_mpsc_e(ctx_src: i64) {
    let _a = p("fixture.rs:31:8 ctx_mpsc_e");
    let x: i64 = ctx_src;
    let _k = 20;
    let r = &x;
    sink(r.clone());
}

pub fn flow_read_mpsc() {
    let _a = p("fixture.rs:39:8 flow_read_mpsc");
    let ctx_s = source();
    let ctx_ch = std::sync::mpsc::channel::<i64>();
    let ctx_tx = ctx_ch.0;
    let ctx_rx = ctx_ch.1;
    let ctx_h = std::thread::spawn(move || {
        let _a = p("fixture.rs:45:36 closure");
        let ctx_sent = ctx_tx.send(ctx_s);
        ctx_sent.unwrap();
    });
    let ctx_got = ctx_rx.recv();
    let ctx_v = ctx_got.unwrap();
    let ctx_r = ctx_h.join();
    ctx_r.unwrap();
    ctx_mpsc_e(ctx_v);
}

pub fn ctx_scope_e(ctx_src: i64) {
    let _a = p("fixture.rs:57:8 ctx_scope_e");
    let x: i64 = ctx_src;
    let _k = 20;
    let r = &x;
    sink(r.clone());
}

pub fn flow_read_scope() {
    let _a = p("fixture.rs:65:8 flow_read_scope");
    let ctx_s = source();
    std::thread::scope(|s| {
        let _a = p("fixture.rs:68:25 closure");
        let ctx_h = s.spawn(|| {
            let _a = p("fixture.rs:70:29 closure");
            ctx_scope_e(ctx_s);
        });
        let ctx_r = ctx_h.join();
        ctx_r.unwrap();
    });
}

pub fn ctx_thread_c(ctx_src: i64) {
    let _a = p("fixture.rs:79:8 ctx_thread_c");
    let x: i64 = 10;
    let _k = ctx_src;
    let r = &x;
    sink(r.clone());
}

pub fn ctrl_1_thread() {
    let _a = p("fixture.rs:87:8 ctrl_1_thread");
    let ctx_s = source();
    let ctx_h = std::thread::spawn(move || {
        let _a = p("fixture.rs:90:36 closure");
        ctx_thread_c(ctx_s);
    });
    let ctx_r = ctx_h.join();
    ctx_r.unwrap();
}

pub fn ctx_mpsc_c(ctx_src: i64) {
    let _a = p("fixture.rs:98:8 ctx_mpsc_c");
    let x: i64 = 10;
    let _k = ctx_src;
    let r = &x;
    sink(r.clone());
}

pub fn ctrl_1_mpsc() {
    let _a = p("fixture.rs:106:8 ctrl_1_mpsc");
    let ctx_s = source();
    let ctx_ch = std::sync::mpsc::channel::<i64>();
    let ctx_tx = ctx_ch.0;
    let ctx_rx = ctx_ch.1;
    let ctx_h = std::thread::spawn(move || {
        let _a = p("fixture.rs:112:36 closure");
        let ctx_sent = ctx_tx.send(ctx_s);
        ctx_sent.unwrap();
    });
    let ctx_got = ctx_rx.recv();
    let ctx_v = ctx_got.unwrap();
    let ctx_r = ctx_h.join();
    ctx_r.unwrap();
    ctx_mpsc_c(ctx_v);
}

pub fn ctx_scope_c(ctx_src: i64) {
    let _a = p("fixture.rs:124:8 ctx_scope_c");
    let x: i64 = 10;
    let _k = ctx_src;
    let r = &x;
    sink(r.clone());
}

pub fn ctrl_1_scope() {
    let _a = p("fixture.rs:132:8 ctrl_1_scope");
    let ctx_s = source();
    std::thread::scope(|s| {
        let _a = p("fixture.rs:135:25 closure");
        let ctx_h = s.spawn(|| {
            let _a = p("fixture.rs:137:29 closure");
            ctx_scope_c(ctx_s);
        });
        let ctx_r = ctx_h.join();
        ctx_r.unwrap();
    });
}

pub fn ctx_thread_se(ctx_src: String) {
    let _a = p("fixture.rs:146:8 ctx_thread_se");
    let x: String = ctx_src;
    let _k = "c20".to_string();
    let r = &x;
    sink_string(r.clone());
}

pub fn flow_read_string_thread() {
    let _a = p("fixture.rs:154:8 flow_read_string_thread");
    let ctx_s = source_string();
    let ctx_h = std::thread::spawn(move || {
        let _a = p("fixture.rs:157:36 closure");
        ctx_thread_se(ctx_s);
    });
    let ctx_r = ctx_h.join();
    ctx_r.unwrap();
}

pub fn ctx_mpsc_se(ctx_src: String) {
    let _a = p("fixture.rs:165:8 ctx_mpsc_se");
    let x: String = ctx_src;
    let _k = "c20".to_string();
    let r = &x;
    sink_string(r.clone());
}

pub fn flow_read_string_mpsc() {
    let _a = p("fixture.rs:173:8 flow_read_string_mpsc");
    let ctx_s = source_string();
    let ctx_ch = std::sync::mpsc::channel::<String>();
    let ctx_tx = ctx_ch.0;
    let ctx_rx = ctx_ch.1;
    let ctx_h = std::thread::spawn(move || {
        let _a = p("fixture.rs:179:36 closure");
        let ctx_sent = ctx_tx.send(ctx_s);
        ctx_sent.unwrap();
    });
    let ctx_got = ctx_rx.recv();
    let ctx_v = ctx_got.unwrap();
    let ctx_r = ctx_h.join();
    ctx_r.unwrap();
    ctx_mpsc_se(ctx_v);
}

pub fn ctx_scope_se(ctx_src: String) {
    let _a = p("fixture.rs:191:8 ctx_scope_se");
    let x: String = ctx_src;
    let _k = "c20".to_string();
    let r = &x;
    sink_string(r.clone());
}

pub fn flow_read_string_scope() {
    let _a = p("fixture.rs:199:8 flow_read_string_scope");
    let ctx_s = source_string();
    std::thread::scope(|s| {
        let _a = p("fixture.rs:202:25 closure");
        let ctx_h = s.spawn(|| {
            let _a = p("fixture.rs:204:29 closure");
            ctx_scope_se(ctx_s);
        });
        let ctx_r = ctx_h.join();
        ctx_r.unwrap();
    });
}

pub fn ctx_thread_sc(ctx_src: String) {
    let _a = p("fixture.rs:213:8 ctx_thread_sc");
    let x: String = "c10".to_string();
    let _k = ctx_src;
    let r = &x;
    sink_string(r.clone());
}

pub fn ctrl_2_thread() {
    let _a = p("fixture.rs:221:8 ctrl_2_thread");
    let ctx_s = source_string();
    let ctx_h = std::thread::spawn(move || {
        let _a = p("fixture.rs:224:36 closure");
        ctx_thread_sc(ctx_s);
    });
    let ctx_r = ctx_h.join();
    ctx_r.unwrap();
}

pub fn ctx_mpsc_sc(ctx_src: String) {
    let _a = p("fixture.rs:232:8 ctx_mpsc_sc");
    let x: String = "c10".to_string();
    let _k = ctx_src;
    let r = &x;
    sink_string(r.clone());
}

pub fn ctrl_2_mpsc() {
    let _a = p("fixture.rs:240:8 ctrl_2_mpsc");
    let ctx_s = source_string();
    let ctx_ch = std::sync::mpsc::channel::<String>();
    let ctx_tx = ctx_ch.0;
    let ctx_rx = ctx_ch.1;
    let ctx_h = std::thread::spawn(move || {
        let _a = p("fixture.rs:246:36 closure");
        let ctx_sent = ctx_tx.send(ctx_s);
        ctx_sent.unwrap();
    });
    let ctx_got = ctx_rx.recv();
    let ctx_v = ctx_got.unwrap();
    let ctx_r = ctx_h.join();
    ctx_r.unwrap();
    ctx_mpsc_sc(ctx_v);
}

pub fn ctx_scope_sc(ctx_src: String) {
    let _a = p("fixture.rs:258:8 ctx_scope_sc");
    let x: String = "c10".to_string();
    let _k = ctx_src;
    let r = &x;
    sink_string(r.clone());
}

pub fn ctrl_2_scope() {
    let _a = p("fixture.rs:266:8 ctrl_2_scope");
    let ctx_s = source_string();
    std::thread::scope(|s| {
        let _a = p("fixture.rs:269:25 closure");
        let ctx_h = s.spawn(|| {
            let _a = p("fixture.rs:271:29 closure");
            ctx_scope_sc(ctx_s);
        });
        let ctx_r = ctx_h.join();
        ctx_r.unwrap();
    });
}
