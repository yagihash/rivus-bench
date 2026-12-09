use crate::rt::{p, t};

pub fn fixture() {
    let _a = p("fixture.rs:3:8 fixture");
    t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{sink, source};

pub fn ctx_thread_e(ctx_src: i64) -> i64 {
    let _a = p("fixture.rs:12:8 ctx_thread_e");
    let a: i64 = ctx_src;
    let _k = 20;
    let r = a as u8 as i64;
    r
}

pub fn flow_operand_thread() {
    let _a = p("fixture.rs:20:8 flow_operand_thread");
    let ctx_s = source();
    let ctx_h = std::thread::spawn(move || -> i64 {
        let _a = p("fixture.rs:23:36 closure");
        ctx_thread_e(ctx_s)
    });
    let ctx_j = ctx_h.join();
    let ctx_r = ctx_j.unwrap();
    sink(ctx_r);
}

pub fn ctx_mpsc_e(ctx_src: i64) -> i64 {
    let _a = p("fixture.rs:32:8 ctx_mpsc_e");
    let a: i64 = ctx_src;
    let _k = 20;
    let r = a as u8 as i64;
    r
}

pub fn flow_operand_mpsc() {
    let _a = p("fixture.rs:40:8 flow_operand_mpsc");
    let ctx_s = source();
    let ctx_ch = std::sync::mpsc::channel::<i64>();
    let ctx_tx = ctx_ch.0;
    let ctx_rx = ctx_ch.1;
    let ctx_h = std::thread::spawn(move || {
        let _a = p("fixture.rs:46:36 closure");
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

pub fn ctx_scope_e(ctx_src: i64) -> i64 {
    let _a = p("fixture.rs:59:8 ctx_scope_e");
    let a: i64 = ctx_src;
    let _k = 20;
    let r = a as u8 as i64;
    r
}

pub fn flow_operand_scope() {
    let _a = p("fixture.rs:67:8 flow_operand_scope");
    let ctx_s = source();
    let ctx_r = std::thread::scope(|s| -> i64 {
        let _a = p("fixture.rs:70:37 closure");
        let ctx_h = s.spawn(|| -> i64 {
            let _a = p("fixture.rs:72:29 closure");
            ctx_scope_e(ctx_s)
        });
        let ctx_j = ctx_h.join();
        ctx_j.unwrap()
    });
    sink(ctx_r);
}

pub fn ctx_thread_c(ctx_src: i64) -> i64 {
    let _a = p("fixture.rs:82:8 ctx_thread_c");
    let a: i64 = 10;
    let _k = ctx_src;
    let r = a as u8 as i64;
    r
}

pub fn ctrl_1_thread() {
    let _a = p("fixture.rs:90:8 ctrl_1_thread");
    let ctx_s = source();
    let ctx_h = std::thread::spawn(move || -> i64 {
        let _a = p("fixture.rs:93:36 closure");
        ctx_thread_c(ctx_s)
    });
    let ctx_j = ctx_h.join();
    let ctx_r = ctx_j.unwrap();
    sink(ctx_r);
}

pub fn ctx_mpsc_c(ctx_src: i64) -> i64 {
    let _a = p("fixture.rs:102:8 ctx_mpsc_c");
    let a: i64 = 10;
    let _k = ctx_src;
    let r = a as u8 as i64;
    r
}

pub fn ctrl_1_mpsc() {
    let _a = p("fixture.rs:110:8 ctrl_1_mpsc");
    let ctx_s = source();
    let ctx_ch = std::sync::mpsc::channel::<i64>();
    let ctx_tx = ctx_ch.0;
    let ctx_rx = ctx_ch.1;
    let ctx_h = std::thread::spawn(move || {
        let _a = p("fixture.rs:116:36 closure");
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

pub fn ctx_scope_c(ctx_src: i64) -> i64 {
    let _a = p("fixture.rs:129:8 ctx_scope_c");
    let a: i64 = 10;
    let _k = ctx_src;
    let r = a as u8 as i64;
    r
}

pub fn ctrl_1_scope() {
    let _a = p("fixture.rs:137:8 ctrl_1_scope");
    let ctx_s = source();
    let ctx_r = std::thread::scope(|s| -> i64 {
        let _a = p("fixture.rs:140:37 closure");
        let ctx_h = s.spawn(|| -> i64 {
            let _a = p("fixture.rs:142:29 closure");
            ctx_scope_c(ctx_s)
        });
        let ctx_j = ctx_h.join();
        ctx_j.unwrap()
    });
    sink(ctx_r);
}
