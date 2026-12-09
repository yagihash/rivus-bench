use crate::rt::{p, t};

pub fn fixture() {
    let _a = p("fixture.rs:3:8 fixture");
    t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{sink, source};

pub fn ctx_thread_i(ctx_src: i64) {
    let _a = p("fixture.rs:12:8 ctx_thread_i");
    macro_rules! low {
        ($skip:expr) => { 0..=2 };
    }
    let n = ctx_src & 3;
    let y: i64 = 20;
    let r = match n {
        low!(y) => 0,
        _ => -5,
    };
    sink(r);
}

pub fn flow_pattern_arm_thread() {
    let _a = p("fixture.rs:26:8 flow_pattern_arm_thread");
    let ctx_s = source();
    let ctx_h = std::thread::spawn(move || {
        let _a = p("fixture.rs:29:36 closure");
        ctx_thread_i(ctx_s);
    });
    let ctx_r = ctx_h.join();
    ctx_r.unwrap();
}

pub fn ctx_mpsc_i(ctx_src: i64) {
    let _a = p("fixture.rs:37:8 ctx_mpsc_i");
    macro_rules! low {
        ($skip:expr) => { 0..=2 };
    }
    let n = ctx_src & 3;
    let y: i64 = 20;
    let r = match n {
        low!(y) => 0,
        _ => -5,
    };
    sink(r);
}

pub fn flow_pattern_arm_mpsc() {
    let _a = p("fixture.rs:51:8 flow_pattern_arm_mpsc");
    let ctx_s = source();
    let ctx_ch = std::sync::mpsc::channel::<i64>();
    let ctx_tx = ctx_ch.0;
    let ctx_rx = ctx_ch.1;
    let ctx_h = std::thread::spawn(move || {
        let _a = p("fixture.rs:57:36 closure");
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
    let _a = p("fixture.rs:69:8 ctx_scope_i");
    macro_rules! low {
        ($skip:expr) => { 0..=2 };
    }
    let n = ctx_src & 3;
    let y: i64 = 20;
    let r = match n {
        low!(y) => 0,
        _ => -5,
    };
    sink(r);
}

pub fn flow_pattern_arm_scope() {
    let _a = p("fixture.rs:83:8 flow_pattern_arm_scope");
    let ctx_s = source();
    std::thread::scope(|s| {
        let _a = p("fixture.rs:86:25 closure");
        let ctx_h = s.spawn(|| {
            let _a = p("fixture.rs:88:29 closure");
            ctx_scope_i(ctx_s);
        });
        let ctx_r = ctx_h.join();
        ctx_r.unwrap();
    });
}

pub fn ctx_thread_c(ctx_src: i64) {
    let _a = p("fixture.rs:97:8 ctx_thread_c");
    macro_rules! low {
        ($skip:expr) => { 0..=2 };
    }
    let n = 10 & 3;
    let y: i64 = ctx_src;
    let r = match n {
        low!(y) => 0,
        _ => -5,
    };
    sink(r);
}

pub fn ctrl_1_thread() {
    let _a = p("fixture.rs:111:8 ctrl_1_thread");
    let ctx_s = source();
    let ctx_h = std::thread::spawn(move || {
        let _a = p("fixture.rs:114:36 closure");
        ctx_thread_c(ctx_s);
    });
    let ctx_r = ctx_h.join();
    ctx_r.unwrap();
}

pub fn ctx_mpsc_c(ctx_src: i64) {
    let _a = p("fixture.rs:122:8 ctx_mpsc_c");
    macro_rules! low {
        ($skip:expr) => { 0..=2 };
    }
    let n = 10 & 3;
    let y: i64 = ctx_src;
    let r = match n {
        low!(y) => 0,
        _ => -5,
    };
    sink(r);
}

pub fn ctrl_1_mpsc() {
    let _a = p("fixture.rs:136:8 ctrl_1_mpsc");
    let ctx_s = source();
    let ctx_ch = std::sync::mpsc::channel::<i64>();
    let ctx_tx = ctx_ch.0;
    let ctx_rx = ctx_ch.1;
    let ctx_h = std::thread::spawn(move || {
        let _a = p("fixture.rs:142:36 closure");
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
    let _a = p("fixture.rs:154:8 ctx_scope_c");
    macro_rules! low {
        ($skip:expr) => { 0..=2 };
    }
    let n = 10 & 3;
    let y: i64 = ctx_src;
    let r = match n {
        low!(y) => 0,
        _ => -5,
    };
    sink(r);
}

pub fn ctrl_1_scope() {
    let _a = p("fixture.rs:168:8 ctrl_1_scope");
    let ctx_s = source();
    std::thread::scope(|s| {
        let _a = p("fixture.rs:171:25 closure");
        let ctx_h = s.spawn(|| {
            let _a = p("fixture.rs:173:29 closure");
            ctx_scope_c(ctx_s);
        });
        let ctx_r = ctx_h.join();
        ctx_r.unwrap();
    });
}
