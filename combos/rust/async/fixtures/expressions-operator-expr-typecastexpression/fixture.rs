use crate::rt::{p, t};

pub fn fixture() {
    let _a = p("fixture.rs:3:8 fixture");
    t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{sink, source};

pub fn ctx_thread_e(ctx_src: i64) {
    let _a = p("fixture.rs:12:8 ctx_thread_e");
    let a: i64 = ctx_src;
    let _k = 20;
    let r = a as u8 as i64;
    sink(r);
}

pub fn flow_operand_thread() {
    let _a = p("fixture.rs:20:8 flow_operand_thread");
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
    let a: i64 = ctx_src;
    let _k = 20;
    let r = a as u8 as i64;
    sink(r);
}

pub fn flow_operand_mpsc() {
    let _a = p("fixture.rs:39:8 flow_operand_mpsc");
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
    let a: i64 = ctx_src;
    let _k = 20;
    let r = a as u8 as i64;
    sink(r);
}

pub fn flow_operand_scope() {
    let _a = p("fixture.rs:65:8 flow_operand_scope");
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
    let a: i64 = 10;
    let _k = ctx_src;
    let r = a as u8 as i64;
    sink(r);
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
    let a: i64 = 10;
    let _k = ctx_src;
    let r = a as u8 as i64;
    sink(r);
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
    let a: i64 = 10;
    let _k = ctx_src;
    let r = a as u8 as i64;
    sink(r);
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
