use crate::rt::{p, t};

pub fn fixture() {
    let _a = p("fixture.rs:3:8 fixture");
    t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{sink, source};

pub fn ctx_thread_e(ctx_src: i64) {
    let _a = p("fixture.rs:12:8 ctx_thread_e");
    let x: i64 = match ctx_src {
        n @ 100.. => n,
        _ => 10,
    };
    let _u: i64 = 30;
    sink(x);
}

pub fn flow_range_value_thread() {
    let _a = p("fixture.rs:22:8 flow_range_value_thread");
    let ctx_s = source();
    let ctx_h = std::thread::spawn(move || {
        let _a = p("fixture.rs:25:36 closure");
        ctx_thread_e(ctx_s);
    });
    let ctx_r = ctx_h.join();
    ctx_r.unwrap();
}

pub fn ctx_mpsc_e(ctx_src: i64) {
    let _a = p("fixture.rs:33:8 ctx_mpsc_e");
    let x: i64 = match ctx_src {
        n @ 100.. => n,
        _ => 10,
    };
    let _u: i64 = 30;
    sink(x);
}

pub fn flow_range_value_mpsc() {
    let _a = p("fixture.rs:43:8 flow_range_value_mpsc");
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

pub fn ctx_scope_e(ctx_src: i64) {
    let _a = p("fixture.rs:61:8 ctx_scope_e");
    let x: i64 = match ctx_src {
        n @ 100.. => n,
        _ => 10,
    };
    let _u: i64 = 30;
    sink(x);
}

pub fn flow_range_value_scope() {
    let _a = p("fixture.rs:71:8 flow_range_value_scope");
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

pub fn ctx_thread_c(ctx_src: i64) {
    let _a = p("fixture.rs:85:8 ctx_thread_c");
    let x: i64 = match 20 {
        n @ 100.. => n,
        _ => 10,
    };
    let _u: i64 = ctx_src;
    sink(x);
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

pub fn ctx_mpsc_c(ctx_src: i64) {
    let _a = p("fixture.rs:106:8 ctx_mpsc_c");
    let x: i64 = match 20 {
        n @ 100.. => n,
        _ => 10,
    };
    let _u: i64 = ctx_src;
    sink(x);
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

pub fn ctx_scope_c(ctx_src: i64) {
    let _a = p("fixture.rs:134:8 ctx_scope_c");
    let x: i64 = match 20 {
        n @ 100.. => n,
        _ => 10,
    };
    let _u: i64 = ctx_src;
    sink(x);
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
