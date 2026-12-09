use crate::rt::{p, t};

pub fn fixture() {
    let _a = p("fixture.rs:3:8 fixture");
    t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{sink, source};

fn flow_part_first_thread_cat((a, b): (i64, i64)) -> i64 { a + &b }

pub fn ctx_thread_e(ctx_src: i64) -> i64 {
    let _a = p("fixture.rs:14:8 ctx_thread_e");
    let a: i64 = ctx_src;
    let b: i64 = 20;
    let u: i64 = 30;
    let r = flow_part_first_thread_cat((a, b));
    r
}

pub fn flow_part_first_thread() {
    let _a = p("fixture.rs:23:8 flow_part_first_thread");
    let ctx_s = source();
    let ctx_h = std::thread::spawn(move || -> i64 {
        let _a = p("fixture.rs:26:36 closure");
        ctx_thread_e(ctx_s)
    });
    let ctx_j = ctx_h.join();
    let ctx_r = ctx_j.unwrap();
    sink(ctx_r);
}

fn flow_part_first_mpsc_cat((a, b): (i64, i64)) -> i64 { a + &b }

pub fn ctx_mpsc_e(ctx_src: i64) -> i64 {
    let _a = p("fixture.rs:37:8 ctx_mpsc_e");
    let a: i64 = ctx_src;
    let b: i64 = 20;
    let u: i64 = 30;
    let r = flow_part_first_mpsc_cat((a, b));
    r
}

pub fn flow_part_first_mpsc() {
    let _a = p("fixture.rs:46:8 flow_part_first_mpsc");
    let ctx_s = source();
    let ctx_ch = std::sync::mpsc::channel::<i64>();
    let ctx_tx = ctx_ch.0;
    let ctx_rx = ctx_ch.1;
    let ctx_h = std::thread::spawn(move || {
        let _a = p("fixture.rs:52:36 closure");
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

fn flow_part_first_scope_cat((a, b): (i64, i64)) -> i64 { a + &b }

pub fn ctx_scope_e(ctx_src: i64) -> i64 {
    let _a = p("fixture.rs:67:8 ctx_scope_e");
    let a: i64 = ctx_src;
    let b: i64 = 20;
    let u: i64 = 30;
    let r = flow_part_first_scope_cat((a, b));
    r
}

pub fn flow_part_first_scope() {
    let _a = p("fixture.rs:76:8 flow_part_first_scope");
    let ctx_s = source();
    let ctx_r = std::thread::scope(|s| -> i64 {
        let _a = p("fixture.rs:79:37 closure");
        let ctx_h = s.spawn(|| -> i64 {
            let _a = p("fixture.rs:81:29 closure");
            ctx_scope_e(ctx_s)
        });
        let ctx_j = ctx_h.join();
        ctx_j.unwrap()
    });
    sink(ctx_r);
}

fn ctrl_1_thread_cat((a, b): (i64, i64)) -> i64 { a + &b }

pub fn ctx_thread_c(ctx_src: i64) -> i64 {
    let _a = p("fixture.rs:93:8 ctx_thread_c");
    let a: i64 = 10;
    let b: i64 = 20;
    let u: i64 = ctx_src;
    let r = ctrl_1_thread_cat((a, b));
    r
}

pub fn ctrl_1_thread() {
    let _a = p("fixture.rs:102:8 ctrl_1_thread");
    let ctx_s = source();
    let ctx_h = std::thread::spawn(move || -> i64 {
        let _a = p("fixture.rs:105:36 closure");
        ctx_thread_c(ctx_s)
    });
    let ctx_j = ctx_h.join();
    let ctx_r = ctx_j.unwrap();
    sink(ctx_r);
}

fn ctrl_1_mpsc_cat((a, b): (i64, i64)) -> i64 { a + &b }

pub fn ctx_mpsc_c(ctx_src: i64) -> i64 {
    let _a = p("fixture.rs:116:8 ctx_mpsc_c");
    let a: i64 = 10;
    let b: i64 = 20;
    let u: i64 = ctx_src;
    let r = ctrl_1_mpsc_cat((a, b));
    r
}

pub fn ctrl_1_mpsc() {
    let _a = p("fixture.rs:125:8 ctrl_1_mpsc");
    let ctx_s = source();
    let ctx_ch = std::sync::mpsc::channel::<i64>();
    let ctx_tx = ctx_ch.0;
    let ctx_rx = ctx_ch.1;
    let ctx_h = std::thread::spawn(move || {
        let _a = p("fixture.rs:131:36 closure");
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

fn ctrl_1_scope_cat((a, b): (i64, i64)) -> i64 { a + &b }

pub fn ctx_scope_c(ctx_src: i64) -> i64 {
    let _a = p("fixture.rs:146:8 ctx_scope_c");
    let a: i64 = 10;
    let b: i64 = 20;
    let u: i64 = ctx_src;
    let r = ctrl_1_scope_cat((a, b));
    r
}

pub fn ctrl_1_scope() {
    let _a = p("fixture.rs:155:8 ctrl_1_scope");
    let ctx_s = source();
    let ctx_r = std::thread::scope(|s| -> i64 {
        let _a = p("fixture.rs:158:37 closure");
        let ctx_h = s.spawn(|| -> i64 {
            let _a = p("fixture.rs:160:29 closure");
            ctx_scope_c(ctx_s)
        });
        let ctx_j = ctx_h.join();
        ctx_j.unwrap()
    });
    sink(ctx_r);
}
