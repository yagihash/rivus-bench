use crate::rt::{p, t};

pub fn fixture() {
    let _a = p("fixture.rs:3:8 fixture");
    t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{sink, source};

pub fn ctx_thread_e(ctx_src: i64) -> i64 {
    let _a = p("fixture.rs:12:8 ctx_thread_e");
    macro_rules! tail {
        ($first:expr $(, $rest:expr)+) => { 0 $( + &$rest )+ };
    }
    let x: i64 = 10;
    let y: i64 = ctx_src;
    let z: i64 = 30;
    let r = tail!(x, y, z);
    r
}

pub fn flow_repeat_first_thread() {
    let _a = p("fixture.rs:24:8 flow_repeat_first_thread");
    let ctx_s = source();
    let ctx_h = std::thread::spawn(move || -> i64 {
        let _a = p("fixture.rs:27:36 closure");
        ctx_thread_e(ctx_s)
    });
    let ctx_j = ctx_h.join();
    let ctx_r = ctx_j.unwrap();
    sink(ctx_r);
}

pub fn ctx_mpsc_e(ctx_src: i64) -> i64 {
    let _a = p("fixture.rs:36:8 ctx_mpsc_e");
    macro_rules! tail {
        ($first:expr $(, $rest:expr)+) => { 0 $( + &$rest )+ };
    }
    let x: i64 = 10;
    let y: i64 = ctx_src;
    let z: i64 = 30;
    let r = tail!(x, y, z);
    r
}

pub fn flow_repeat_first_mpsc() {
    let _a = p("fixture.rs:48:8 flow_repeat_first_mpsc");
    let ctx_s = source();
    let ctx_ch = std::sync::mpsc::channel::<i64>();
    let ctx_tx = ctx_ch.0;
    let ctx_rx = ctx_ch.1;
    let ctx_h = std::thread::spawn(move || {
        let _a = p("fixture.rs:54:36 closure");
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
    let _a = p("fixture.rs:67:8 ctx_scope_e");
    macro_rules! tail {
        ($first:expr $(, $rest:expr)+) => { 0 $( + &$rest )+ };
    }
    let x: i64 = 10;
    let y: i64 = ctx_src;
    let z: i64 = 30;
    let r = tail!(x, y, z);
    r
}

pub fn flow_repeat_first_scope() {
    let _a = p("fixture.rs:79:8 flow_repeat_first_scope");
    let ctx_s = source();
    let ctx_r = std::thread::scope(|s| -> i64 {
        let _a = p("fixture.rs:82:37 closure");
        let ctx_h = s.spawn(|| -> i64 {
            let _a = p("fixture.rs:84:29 closure");
            ctx_scope_e(ctx_s)
        });
        let ctx_j = ctx_h.join();
        ctx_j.unwrap()
    });
    sink(ctx_r);
}

pub fn ctx_thread_c(ctx_src: i64) -> i64 {
    let _a = p("fixture.rs:94:8 ctx_thread_c");
    macro_rules! tail {
        ($first:expr $(, $rest:expr)+) => { 0 $( + &$rest )+ };
    }
    let x: i64 = ctx_src;
    let y: i64 = 20;
    let z: i64 = 30;
    let r = tail!(x, y, z);
    r
}

pub fn ctrl_1_thread() {
    let _a = p("fixture.rs:106:8 ctrl_1_thread");
    let ctx_s = source();
    let ctx_h = std::thread::spawn(move || -> i64 {
        let _a = p("fixture.rs:109:36 closure");
        ctx_thread_c(ctx_s)
    });
    let ctx_j = ctx_h.join();
    let ctx_r = ctx_j.unwrap();
    sink(ctx_r);
}

pub fn ctx_mpsc_c(ctx_src: i64) -> i64 {
    let _a = p("fixture.rs:118:8 ctx_mpsc_c");
    macro_rules! tail {
        ($first:expr $(, $rest:expr)+) => { 0 $( + &$rest )+ };
    }
    let x: i64 = ctx_src;
    let y: i64 = 20;
    let z: i64 = 30;
    let r = tail!(x, y, z);
    r
}

pub fn ctrl_1_mpsc() {
    let _a = p("fixture.rs:130:8 ctrl_1_mpsc");
    let ctx_s = source();
    let ctx_ch = std::sync::mpsc::channel::<i64>();
    let ctx_tx = ctx_ch.0;
    let ctx_rx = ctx_ch.1;
    let ctx_h = std::thread::spawn(move || {
        let _a = p("fixture.rs:136:36 closure");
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
    let _a = p("fixture.rs:149:8 ctx_scope_c");
    macro_rules! tail {
        ($first:expr $(, $rest:expr)+) => { 0 $( + &$rest )+ };
    }
    let x: i64 = ctx_src;
    let y: i64 = 20;
    let z: i64 = 30;
    let r = tail!(x, y, z);
    r
}

pub fn ctrl_1_scope() {
    let _a = p("fixture.rs:161:8 ctrl_1_scope");
    let ctx_s = source();
    let ctx_r = std::thread::scope(|s| -> i64 {
        let _a = p("fixture.rs:164:37 closure");
        let ctx_h = s.spawn(|| -> i64 {
            let _a = p("fixture.rs:166:29 closure");
            ctx_scope_c(ctx_s)
        });
        let ctx_j = ctx_h.join();
        ctx_j.unwrap()
    });
    sink(ctx_r);
}
