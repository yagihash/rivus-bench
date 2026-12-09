use crate::rt::{p, t};

pub fn fixture() {
    let _a = p("fixture.rs:3:8 fixture");
    t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{d, sink, source};

pub fn ctx_thread_e(ctx_src: i64) {
    let _a = p("fixture.rs:12:8 ctx_thread_e");
    let c: i64 = if d() {
        ctx_src
    } else {
        -5
    };
    let x: i64 = match c {
        n @ 0.. => n,
        _ => 10,
    };
    let _u: i64 = 30;
    sink(x);
}

pub fn flow_range_value_thread() {
    let _a = p("fixture.rs:27:8 flow_range_value_thread");
    let ctx_s = source();
    let ctx_h = std::thread::spawn(move || {
        let _a = p("fixture.rs:30:36 closure");
        ctx_thread_e(ctx_s);
    });
    let ctx_r = ctx_h.join();
    ctx_r.unwrap();
}

pub fn ctx_mpsc_e(ctx_src: i64) {
    let _a = p("fixture.rs:38:8 ctx_mpsc_e");
    let c: i64 = if d() {
        ctx_src
    } else {
        -5
    };
    let x: i64 = match c {
        n @ 0.. => n,
        _ => 10,
    };
    let _u: i64 = 30;
    sink(x);
}

pub fn flow_range_value_mpsc() {
    let _a = p("fixture.rs:53:8 flow_range_value_mpsc");
    let ctx_s = source();
    let ctx_ch = std::sync::mpsc::channel::<i64>();
    let ctx_tx = ctx_ch.0;
    let ctx_rx = ctx_ch.1;
    let ctx_h = std::thread::spawn(move || {
        let _a = p("fixture.rs:59:36 closure");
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
    let _a = p("fixture.rs:71:8 ctx_scope_e");
    let c: i64 = if d() {
        ctx_src
    } else {
        -5
    };
    let x: i64 = match c {
        n @ 0.. => n,
        _ => 10,
    };
    let _u: i64 = 30;
    sink(x);
}

pub fn flow_range_value_scope() {
    let _a = p("fixture.rs:86:8 flow_range_value_scope");
    let ctx_s = source();
    std::thread::scope(|s| {
        let _a = p("fixture.rs:89:25 closure");
        let ctx_h = s.spawn(|| {
            let _a = p("fixture.rs:91:29 closure");
            ctx_scope_e(ctx_s);
        });
        let ctx_r = ctx_h.join();
        ctx_r.unwrap();
    });
}

pub fn ctx_thread_c(ctx_src: i64) {
    let _a = p("fixture.rs:100:8 ctx_thread_c");
    let c: i64 = if d() {
        20
    } else {
        -5
    };
    let x: i64 = match c {
        n @ 0.. => n,
        _ => 10,
    };
    let _u: i64 = ctx_src;
    sink(x);
}

pub fn ctrl_1_thread() {
    let _a = p("fixture.rs:115:8 ctrl_1_thread");
    let ctx_s = source();
    let ctx_h = std::thread::spawn(move || {
        let _a = p("fixture.rs:118:36 closure");
        ctx_thread_c(ctx_s);
    });
    let ctx_r = ctx_h.join();
    ctx_r.unwrap();
}

pub fn ctx_mpsc_c(ctx_src: i64) {
    let _a = p("fixture.rs:126:8 ctx_mpsc_c");
    let c: i64 = if d() {
        20
    } else {
        -5
    };
    let x: i64 = match c {
        n @ 0.. => n,
        _ => 10,
    };
    let _u: i64 = ctx_src;
    sink(x);
}

pub fn ctrl_1_mpsc() {
    let _a = p("fixture.rs:141:8 ctrl_1_mpsc");
    let ctx_s = source();
    let ctx_ch = std::sync::mpsc::channel::<i64>();
    let ctx_tx = ctx_ch.0;
    let ctx_rx = ctx_ch.1;
    let ctx_h = std::thread::spawn(move || {
        let _a = p("fixture.rs:147:36 closure");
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
    let _a = p("fixture.rs:159:8 ctx_scope_c");
    let c: i64 = if d() {
        20
    } else {
        -5
    };
    let x: i64 = match c {
        n @ 0.. => n,
        _ => 10,
    };
    let _u: i64 = ctx_src;
    sink(x);
}

pub fn ctrl_1_scope() {
    let _a = p("fixture.rs:174:8 ctrl_1_scope");
    let ctx_s = source();
    std::thread::scope(|s| {
        let _a = p("fixture.rs:177:25 closure");
        let ctx_h = s.spawn(|| {
            let _a = p("fixture.rs:179:29 closure");
            ctx_scope_c(ctx_s);
        });
        let ctx_r = ctx_h.join();
        ctx_r.unwrap();
    });
}
