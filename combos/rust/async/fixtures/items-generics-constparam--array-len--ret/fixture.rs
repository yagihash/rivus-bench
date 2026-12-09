use crate::rt::{p, t};

pub fn fixture() {
    let _a = p("fixture.rs:3:8 fixture");
    t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{sink, source};

fn flow_elem_thread_first<const N: usize>(a: [i64; N]) -> i64 {
    let _a = p("fixture.rs:12:4 flow_elem_thread_first");
    let _n = N;
    a[0].clone()
}

pub fn ctx_thread_e(ctx_src: i64) -> i64 {
    let _a = p("fixture.rs:18:8 ctx_thread_e");
    let a: i64 = ctx_src;
    let u: i64 = 20;
    let arr: [i64; 2] = [a, u];
    let r = flow_elem_thread_first(arr);
    r
}

pub fn flow_elem_thread() {
    let _a = p("fixture.rs:27:8 flow_elem_thread");
    let ctx_s = source();
    let ctx_h = std::thread::spawn(move || -> i64 {
        let _a = p("fixture.rs:30:36 closure");
        ctx_thread_e(ctx_s)
    });
    let ctx_j = ctx_h.join();
    let ctx_r = ctx_j.unwrap();
    sink(ctx_r);
}

fn flow_elem_mpsc_first<const N: usize>(a: [i64; N]) -> i64 {
    let _a = p("fixture.rs:39:4 flow_elem_mpsc_first");
    let _n = N;
    a[0].clone()
}

pub fn ctx_mpsc_e(ctx_src: i64) -> i64 {
    let _a = p("fixture.rs:45:8 ctx_mpsc_e");
    let a: i64 = ctx_src;
    let u: i64 = 20;
    let arr: [i64; 2] = [a, u];
    let r = flow_elem_mpsc_first(arr);
    r
}

pub fn flow_elem_mpsc() {
    let _a = p("fixture.rs:54:8 flow_elem_mpsc");
    let ctx_s = source();
    let ctx_ch = std::sync::mpsc::channel::<i64>();
    let ctx_tx = ctx_ch.0;
    let ctx_rx = ctx_ch.1;
    let ctx_h = std::thread::spawn(move || {
        let _a = p("fixture.rs:60:36 closure");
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

fn flow_elem_scope_first<const N: usize>(a: [i64; N]) -> i64 {
    let _a = p("fixture.rs:73:4 flow_elem_scope_first");
    let _n = N;
    a[0].clone()
}

pub fn ctx_scope_e(ctx_src: i64) -> i64 {
    let _a = p("fixture.rs:79:8 ctx_scope_e");
    let a: i64 = ctx_src;
    let u: i64 = 20;
    let arr: [i64; 2] = [a, u];
    let r = flow_elem_scope_first(arr);
    r
}

pub fn flow_elem_scope() {
    let _a = p("fixture.rs:88:8 flow_elem_scope");
    let ctx_s = source();
    let ctx_r = std::thread::scope(|s| -> i64 {
        let _a = p("fixture.rs:91:37 closure");
        let ctx_h = s.spawn(|| -> i64 {
            let _a = p("fixture.rs:93:29 closure");
            ctx_scope_e(ctx_s)
        });
        let ctx_j = ctx_h.join();
        ctx_j.unwrap()
    });
    sink(ctx_r);
}

fn ctrl_1_thread_first<const N: usize>(a: [i64; N]) -> i64 {
    let _a = p("fixture.rs:103:4 ctrl_1_thread_first");
    let _n = N;
    a[0].clone()
}

pub fn ctx_thread_c(ctx_src: i64) -> i64 {
    let _a = p("fixture.rs:109:8 ctx_thread_c");
    let a: i64 = 10;
    let u: i64 = ctx_src;
    let arr: [i64; 2] = [a, u];
    let r = ctrl_1_thread_first(arr);
    r
}

pub fn ctrl_1_thread() {
    let _a = p("fixture.rs:118:8 ctrl_1_thread");
    let ctx_s = source();
    let ctx_h = std::thread::spawn(move || -> i64 {
        let _a = p("fixture.rs:121:36 closure");
        ctx_thread_c(ctx_s)
    });
    let ctx_j = ctx_h.join();
    let ctx_r = ctx_j.unwrap();
    sink(ctx_r);
}

fn ctrl_1_mpsc_first<const N: usize>(a: [i64; N]) -> i64 {
    let _a = p("fixture.rs:130:4 ctrl_1_mpsc_first");
    let _n = N;
    a[0].clone()
}

pub fn ctx_mpsc_c(ctx_src: i64) -> i64 {
    let _a = p("fixture.rs:136:8 ctx_mpsc_c");
    let a: i64 = 10;
    let u: i64 = ctx_src;
    let arr: [i64; 2] = [a, u];
    let r = ctrl_1_mpsc_first(arr);
    r
}

pub fn ctrl_1_mpsc() {
    let _a = p("fixture.rs:145:8 ctrl_1_mpsc");
    let ctx_s = source();
    let ctx_ch = std::sync::mpsc::channel::<i64>();
    let ctx_tx = ctx_ch.0;
    let ctx_rx = ctx_ch.1;
    let ctx_h = std::thread::spawn(move || {
        let _a = p("fixture.rs:151:36 closure");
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

fn ctrl_1_scope_first<const N: usize>(a: [i64; N]) -> i64 {
    let _a = p("fixture.rs:164:4 ctrl_1_scope_first");
    let _n = N;
    a[0].clone()
}

pub fn ctx_scope_c(ctx_src: i64) -> i64 {
    let _a = p("fixture.rs:170:8 ctx_scope_c");
    let a: i64 = 10;
    let u: i64 = ctx_src;
    let arr: [i64; 2] = [a, u];
    let r = ctrl_1_scope_first(arr);
    r
}

pub fn ctrl_1_scope() {
    let _a = p("fixture.rs:179:8 ctrl_1_scope");
    let ctx_s = source();
    let ctx_r = std::thread::scope(|s| -> i64 {
        let _a = p("fixture.rs:182:37 closure");
        let ctx_h = s.spawn(|| -> i64 {
            let _a = p("fixture.rs:184:29 closure");
            ctx_scope_c(ctx_s)
        });
        let ctx_j = ctx_h.join();
        ctx_j.unwrap()
    });
    sink(ctx_r);
}
