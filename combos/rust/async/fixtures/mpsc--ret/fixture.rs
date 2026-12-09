use crate::rt::{p, t};

pub fn fixture() {
    let _a = p("fixture.rs:3:8 fixture");
    t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{sink, source};

pub fn ctx_thread_e(ctx_src: i64) -> i64 {
    let _a = p("fixture.rs:12:8 ctx_thread_e");
    let x: i64 = ctx_src;
    let y: i64 = 20;
    let ch = std::sync::mpsc::channel::<i64>();
    let tx = ch.0;
    let rx = ch.1;
    let h = std::thread::spawn(move || {
        let _a = p("fixture.rs:19:32 closure");
        let _s = tx.send(x);
    });
    let _r = h.join();
    let got = rx.recv();
    let v = got.unwrap();
    v
}

pub fn flow_mpsc_send_thread() {
    let _a = p("fixture.rs:29:8 flow_mpsc_send_thread");
    let ctx_s = source();
    let ctx_h = std::thread::spawn(move || -> i64 {
        let _a = p("fixture.rs:32:36 closure");
        ctx_thread_e(ctx_s)
    });
    let ctx_j = ctx_h.join();
    let ctx_r = ctx_j.unwrap();
    sink(ctx_r);
}

pub fn ctx_mpsc_e(ctx_src: i64) -> i64 {
    let _a = p("fixture.rs:41:8 ctx_mpsc_e");
    let x: i64 = ctx_src;
    let y: i64 = 20;
    let ch = std::sync::mpsc::channel::<i64>();
    let tx = ch.0;
    let rx = ch.1;
    let h = std::thread::spawn(move || {
        let _a = p("fixture.rs:48:32 closure");
        let _s = tx.send(x);
    });
    let _r = h.join();
    let got = rx.recv();
    let v = got.unwrap();
    v
}

pub fn flow_mpsc_send_mpsc() {
    let _a = p("fixture.rs:58:8 flow_mpsc_send_mpsc");
    let ctx_s = source();
    let ctx_ch = std::sync::mpsc::channel::<i64>();
    let ctx_tx = ctx_ch.0;
    let ctx_rx = ctx_ch.1;
    let ctx_h = std::thread::spawn(move || {
        let _a = p("fixture.rs:64:36 closure");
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
    let _a = p("fixture.rs:77:8 ctx_scope_e");
    let x: i64 = ctx_src;
    let y: i64 = 20;
    let ch = std::sync::mpsc::channel::<i64>();
    let tx = ch.0;
    let rx = ch.1;
    let h = std::thread::spawn(move || {
        let _a = p("fixture.rs:84:32 closure");
        let _s = tx.send(x);
    });
    let _r = h.join();
    let got = rx.recv();
    let v = got.unwrap();
    v
}

pub fn flow_mpsc_send_scope() {
    let _a = p("fixture.rs:94:8 flow_mpsc_send_scope");
    let ctx_s = source();
    let ctx_r = std::thread::scope(|s| -> i64 {
        let _a = p("fixture.rs:97:37 closure");
        let ctx_h = s.spawn(|| -> i64 {
            let _a = p("fixture.rs:99:29 closure");
            ctx_scope_e(ctx_s)
        });
        let ctx_j = ctx_h.join();
        ctx_j.unwrap()
    });
    sink(ctx_r);
}

pub fn ctx_thread_c(ctx_src: i64) -> i64 {
    let _a = p("fixture.rs:109:8 ctx_thread_c");
    let x: i64 = 10;
    let y: i64 = ctx_src;
    let ch = std::sync::mpsc::channel::<i64>();
    let tx = ch.0;
    let rx = ch.1;
    let h = std::thread::spawn(move || {
        let _a = p("fixture.rs:116:32 closure");
        let _s = tx.send(x);
    });
    let _r = h.join();
    let got = rx.recv();
    let v = got.unwrap();
    v
}

pub fn ctrl_1_thread() {
    let _a = p("fixture.rs:126:8 ctrl_1_thread");
    let ctx_s = source();
    let ctx_h = std::thread::spawn(move || -> i64 {
        let _a = p("fixture.rs:129:36 closure");
        ctx_thread_c(ctx_s)
    });
    let ctx_j = ctx_h.join();
    let ctx_r = ctx_j.unwrap();
    sink(ctx_r);
}

pub fn ctx_mpsc_c(ctx_src: i64) -> i64 {
    let _a = p("fixture.rs:138:8 ctx_mpsc_c");
    let x: i64 = 10;
    let y: i64 = ctx_src;
    let ch = std::sync::mpsc::channel::<i64>();
    let tx = ch.0;
    let rx = ch.1;
    let h = std::thread::spawn(move || {
        let _a = p("fixture.rs:145:32 closure");
        let _s = tx.send(x);
    });
    let _r = h.join();
    let got = rx.recv();
    let v = got.unwrap();
    v
}

pub fn ctrl_1_mpsc() {
    let _a = p("fixture.rs:155:8 ctrl_1_mpsc");
    let ctx_s = source();
    let ctx_ch = std::sync::mpsc::channel::<i64>();
    let ctx_tx = ctx_ch.0;
    let ctx_rx = ctx_ch.1;
    let ctx_h = std::thread::spawn(move || {
        let _a = p("fixture.rs:161:36 closure");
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
    let _a = p("fixture.rs:174:8 ctx_scope_c");
    let x: i64 = 10;
    let y: i64 = ctx_src;
    let ch = std::sync::mpsc::channel::<i64>();
    let tx = ch.0;
    let rx = ch.1;
    let h = std::thread::spawn(move || {
        let _a = p("fixture.rs:181:32 closure");
        let _s = tx.send(x);
    });
    let _r = h.join();
    let got = rx.recv();
    let v = got.unwrap();
    v
}

pub fn ctrl_1_scope() {
    let _a = p("fixture.rs:191:8 ctrl_1_scope");
    let ctx_s = source();
    let ctx_r = std::thread::scope(|s| -> i64 {
        let _a = p("fixture.rs:194:37 closure");
        let ctx_h = s.spawn(|| -> i64 {
            let _a = p("fixture.rs:196:29 closure");
            ctx_scope_c(ctx_s)
        });
        let ctx_j = ctx_h.join();
        ctx_j.unwrap()
    });
    sink(ctx_r);
}
