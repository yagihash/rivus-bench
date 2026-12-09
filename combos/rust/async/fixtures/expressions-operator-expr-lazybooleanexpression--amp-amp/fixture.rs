use crate::rt::{p, t};

pub fn fixture() {
    let _a = p("fixture.rs:3:8 fixture");
    t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{sink, source};

pub fn ctx_thread_e(ctx_src: i64) {
    let _a = p("fixture.rs:12:8 ctx_thread_e");
    let a = (ctx_src & 1) == 0;
    let b = (30 & 1) == 0;
    let _k = 20;
    let mut s: i64 = 0;
    let r = (a && b) as i64;
    let _t = a && { s = 1; true };
    sink(r * 2 + s);
}

pub fn flow_left_thread() {
    let _a = p("fixture.rs:23:8 flow_left_thread");
    let ctx_s = source();
    let ctx_h = std::thread::spawn(move || {
        let _a = p("fixture.rs:26:36 closure");
        ctx_thread_e(ctx_s);
    });
    let ctx_r = ctx_h.join();
    ctx_r.unwrap();
}

pub fn ctx_mpsc_e(ctx_src: i64) {
    let _a = p("fixture.rs:34:8 ctx_mpsc_e");
    let a = (ctx_src & 1) == 0;
    let b = (30 & 1) == 0;
    let _k = 20;
    let mut s: i64 = 0;
    let r = (a && b) as i64;
    let _t = a && { s = 1; true };
    sink(r * 2 + s);
}

pub fn flow_left_mpsc() {
    let _a = p("fixture.rs:45:8 flow_left_mpsc");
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

pub fn ctx_scope_e(ctx_src: i64) {
    let _a = p("fixture.rs:63:8 ctx_scope_e");
    let a = (ctx_src & 1) == 0;
    let b = (30 & 1) == 0;
    let _k = 20;
    let mut s: i64 = 0;
    let r = (a && b) as i64;
    let _t = a && { s = 1; true };
    sink(r * 2 + s);
}

pub fn flow_left_scope() {
    let _a = p("fixture.rs:74:8 flow_left_scope");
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

pub fn ctx_thread_i(ctx_src: i64) {
    let _a = p("fixture.rs:88:8 ctx_thread_i");
    let a = (ctx_src & 1) == 0;
    let b = (30 & 1) == 0;
    let _k = 20;
    let mut s: i64 = 0;
    let r = (a && b) as i64;
    let _t = a && { s = 1; true };
    sink(r * 2 + s);
}

pub fn flow_short_circuit_thread() {
    let _a = p("fixture.rs:99:8 flow_short_circuit_thread");
    let ctx_s = source();
    let ctx_h = std::thread::spawn(move || {
        let _a = p("fixture.rs:102:36 closure");
        ctx_thread_i(ctx_s);
    });
    let ctx_r = ctx_h.join();
    ctx_r.unwrap();
}

pub fn ctx_mpsc_i(ctx_src: i64) {
    let _a = p("fixture.rs:110:8 ctx_mpsc_i");
    let a = (ctx_src & 1) == 0;
    let b = (30 & 1) == 0;
    let _k = 20;
    let mut s: i64 = 0;
    let r = (a && b) as i64;
    let _t = a && { s = 1; true };
    sink(r * 2 + s);
}

pub fn flow_short_circuit_mpsc() {
    let _a = p("fixture.rs:121:8 flow_short_circuit_mpsc");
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
    ctx_mpsc_i(ctx_v);
}

pub fn ctx_scope_i(ctx_src: i64) {
    let _a = p("fixture.rs:139:8 ctx_scope_i");
    let a = (ctx_src & 1) == 0;
    let b = (30 & 1) == 0;
    let _k = 20;
    let mut s: i64 = 0;
    let r = (a && b) as i64;
    let _t = a && { s = 1; true };
    sink(r * 2 + s);
}

pub fn flow_short_circuit_scope() {
    let _a = p("fixture.rs:150:8 flow_short_circuit_scope");
    let ctx_s = source();
    std::thread::scope(|s| {
        let _a = p("fixture.rs:153:25 closure");
        let ctx_h = s.spawn(|| {
            let _a = p("fixture.rs:155:29 closure");
            ctx_scope_i(ctx_s);
        });
        let ctx_r = ctx_h.join();
        ctx_r.unwrap();
    });
}

pub fn ctx_thread_c(ctx_src: i64) {
    let _a = p("fixture.rs:164:8 ctx_thread_c");
    let a = (10 & 1) == 0;
    let b = (30 & 1) == 0;
    let _k = ctx_src;
    let mut s: i64 = 0;
    let r = (a && b) as i64;
    let _t = a && { s = 1; true };
    sink(r * 2 + s);
}

pub fn ctrl_1_thread() {
    let _a = p("fixture.rs:175:8 ctrl_1_thread");
    let ctx_s = source();
    let ctx_h = std::thread::spawn(move || {
        let _a = p("fixture.rs:178:36 closure");
        ctx_thread_c(ctx_s);
    });
    let ctx_r = ctx_h.join();
    ctx_r.unwrap();
}

pub fn ctx_mpsc_c(ctx_src: i64) {
    let _a = p("fixture.rs:186:8 ctx_mpsc_c");
    let a = (10 & 1) == 0;
    let b = (30 & 1) == 0;
    let _k = ctx_src;
    let mut s: i64 = 0;
    let r = (a && b) as i64;
    let _t = a && { s = 1; true };
    sink(r * 2 + s);
}

pub fn ctrl_1_mpsc() {
    let _a = p("fixture.rs:197:8 ctrl_1_mpsc");
    let ctx_s = source();
    let ctx_ch = std::sync::mpsc::channel::<i64>();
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
    ctx_mpsc_c(ctx_v);
}

pub fn ctx_scope_c(ctx_src: i64) {
    let _a = p("fixture.rs:215:8 ctx_scope_c");
    let a = (10 & 1) == 0;
    let b = (30 & 1) == 0;
    let _k = ctx_src;
    let mut s: i64 = 0;
    let r = (a && b) as i64;
    let _t = a && { s = 1; true };
    sink(r * 2 + s);
}

pub fn ctrl_1_scope() {
    let _a = p("fixture.rs:226:8 ctrl_1_scope");
    let ctx_s = source();
    std::thread::scope(|s| {
        let _a = p("fixture.rs:229:25 closure");
        let ctx_h = s.spawn(|| {
            let _a = p("fixture.rs:231:29 closure");
            ctx_scope_c(ctx_s);
        });
        let ctx_r = ctx_h.join();
        ctx_r.unwrap();
    });
}
