use crate::rt::{p, t};

pub fn fixture() {
    let _a = p("fixture.rs:3:8 fixture");
    t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{d, sink, source};

pub fn ctx_thread_e(ctx_src: i64) -> i64 {
    let _a = p("fixture.rs:12:8 ctx_thread_e");
    let i1: i64 = ctx_src;
    let i2: i64 = 20;
    let mut v: [i64; 2] = [i1, i2];
    let u: i64 = 30;
    v.sort_by(|a, b| {
        let _a = p("fixture.rs:18:15 closure");
        a.cmp(b)
    });
    let first = v[0].clone();
    let second = v[1].clone();
    let r = if crate::rt::d() { first } else { second };
    r
}

pub fn flow_element_first_thread() {
    let _a = p("fixture.rs:28:8 flow_element_first_thread");
    let ctx_s = source();
    let ctx_h = std::thread::spawn(move || -> i64 {
        let _a = p("fixture.rs:31:36 closure");
        ctx_thread_e(ctx_s)
    });
    let ctx_j = ctx_h.join();
    let ctx_r = ctx_j.unwrap();
    sink(ctx_r);
}

pub fn ctx_mpsc_e(ctx_src: i64) -> i64 {
    let _a = p("fixture.rs:40:8 ctx_mpsc_e");
    let i1: i64 = ctx_src;
    let i2: i64 = 20;
    let mut v: [i64; 2] = [i1, i2];
    let u: i64 = 30;
    v.sort_by(|a, b| {
        let _a = p("fixture.rs:46:15 closure");
        a.cmp(b)
    });
    let first = v[0].clone();
    let second = v[1].clone();
    let r = if crate::rt::d() { first } else { second };
    r
}

pub fn flow_element_first_mpsc() {
    let _a = p("fixture.rs:56:8 flow_element_first_mpsc");
    let ctx_s = source();
    let ctx_ch = std::sync::mpsc::channel::<i64>();
    let ctx_tx = ctx_ch.0;
    let ctx_rx = ctx_ch.1;
    let ctx_h = std::thread::spawn(move || {
        let _a = p("fixture.rs:62:36 closure");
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
    let _a = p("fixture.rs:75:8 ctx_scope_e");
    let i1: i64 = ctx_src;
    let i2: i64 = 20;
    let mut v: [i64; 2] = [i1, i2];
    let u: i64 = 30;
    v.sort_by(|a, b| {
        let _a = p("fixture.rs:81:15 closure");
        a.cmp(b)
    });
    let first = v[0].clone();
    let second = v[1].clone();
    let r = if crate::rt::d() { first } else { second };
    r
}

pub fn flow_element_first_scope() {
    let _a = p("fixture.rs:91:8 flow_element_first_scope");
    let ctx_s = source();
    let ctx_r = std::thread::scope(|s| -> i64 {
        let _a = p("fixture.rs:94:37 closure");
        let ctx_h = s.spawn(|| -> i64 {
            let _a = p("fixture.rs:96:29 closure");
            ctx_scope_e(ctx_s)
        });
        let ctx_j = ctx_h.join();
        ctx_j.unwrap()
    });
    sink(ctx_r);
}

pub fn ctx_thread_c(ctx_src: i64) -> i64 {
    let _a = p("fixture.rs:106:8 ctx_thread_c");
    let i1: i64 = 10;
    let i2: i64 = 20;
    let mut v: [i64; 2] = [i1, i2];
    let u: i64 = ctx_src;
    v.sort_by(|a, b| {
        let _a = p("fixture.rs:112:15 closure");
        a.cmp(b)
    });
    let first = v[0].clone();
    let second = v[1].clone();
    let r = if crate::rt::d() { first } else { second };
    r
}

pub fn ctrl_1_thread() {
    let _a = p("fixture.rs:122:8 ctrl_1_thread");
    let ctx_s = source();
    let ctx_h = std::thread::spawn(move || -> i64 {
        let _a = p("fixture.rs:125:36 closure");
        ctx_thread_c(ctx_s)
    });
    let ctx_j = ctx_h.join();
    let ctx_r = ctx_j.unwrap();
    sink(ctx_r);
}

pub fn ctx_mpsc_c(ctx_src: i64) -> i64 {
    let _a = p("fixture.rs:134:8 ctx_mpsc_c");
    let i1: i64 = 10;
    let i2: i64 = 20;
    let mut v: [i64; 2] = [i1, i2];
    let u: i64 = ctx_src;
    v.sort_by(|a, b| {
        let _a = p("fixture.rs:140:15 closure");
        a.cmp(b)
    });
    let first = v[0].clone();
    let second = v[1].clone();
    let r = if crate::rt::d() { first } else { second };
    r
}

pub fn ctrl_1_mpsc() {
    let _a = p("fixture.rs:150:8 ctrl_1_mpsc");
    let ctx_s = source();
    let ctx_ch = std::sync::mpsc::channel::<i64>();
    let ctx_tx = ctx_ch.0;
    let ctx_rx = ctx_ch.1;
    let ctx_h = std::thread::spawn(move || {
        let _a = p("fixture.rs:156:36 closure");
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
    let _a = p("fixture.rs:169:8 ctx_scope_c");
    let i1: i64 = 10;
    let i2: i64 = 20;
    let mut v: [i64; 2] = [i1, i2];
    let u: i64 = ctx_src;
    v.sort_by(|a, b| {
        let _a = p("fixture.rs:175:15 closure");
        a.cmp(b)
    });
    let first = v[0].clone();
    let second = v[1].clone();
    let r = if crate::rt::d() { first } else { second };
    r
}

pub fn ctrl_1_scope() {
    let _a = p("fixture.rs:185:8 ctrl_1_scope");
    let ctx_s = source();
    let ctx_r = std::thread::scope(|s| -> i64 {
        let _a = p("fixture.rs:188:37 closure");
        let ctx_h = s.spawn(|| -> i64 {
            let _a = p("fixture.rs:190:29 closure");
            ctx_scope_c(ctx_s)
        });
        let ctx_j = ctx_h.join();
        ctx_j.unwrap()
    });
    sink(ctx_r);
}
