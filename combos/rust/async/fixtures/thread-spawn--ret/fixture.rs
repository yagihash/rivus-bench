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
    let h = std::thread::spawn(move || {
        let _a = p("fixture.rs:16:32 closure");
        x.clone()
    });
    let r = h.join();
    let v = r.unwrap();
    v
}

pub fn flow_spawn_join_thread() {
    let _a = p("fixture.rs:25:8 flow_spawn_join_thread");
    let ctx_s = source();
    let ctx_h = std::thread::spawn(move || -> i64 {
        let _a = p("fixture.rs:28:36 closure");
        ctx_thread_e(ctx_s)
    });
    let ctx_j = ctx_h.join();
    let ctx_r = ctx_j.unwrap();
    sink(ctx_r);
}

pub fn ctx_mpsc_e(ctx_src: i64) -> i64 {
    let _a = p("fixture.rs:37:8 ctx_mpsc_e");
    let x: i64 = ctx_src;
    let y: i64 = 20;
    let h = std::thread::spawn(move || {
        let _a = p("fixture.rs:41:32 closure");
        x.clone()
    });
    let r = h.join();
    let v = r.unwrap();
    v
}

pub fn flow_spawn_join_mpsc() {
    let _a = p("fixture.rs:50:8 flow_spawn_join_mpsc");
    let ctx_s = source();
    let ctx_ch = std::sync::mpsc::channel::<i64>();
    let ctx_tx = ctx_ch.0;
    let ctx_rx = ctx_ch.1;
    let ctx_h = std::thread::spawn(move || {
        let _a = p("fixture.rs:56:36 closure");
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
    let _a = p("fixture.rs:69:8 ctx_scope_e");
    let x: i64 = ctx_src;
    let y: i64 = 20;
    let h = std::thread::spawn(move || {
        let _a = p("fixture.rs:73:32 closure");
        x.clone()
    });
    let r = h.join();
    let v = r.unwrap();
    v
}

pub fn flow_spawn_join_scope() {
    let _a = p("fixture.rs:82:8 flow_spawn_join_scope");
    let ctx_s = source();
    let ctx_r = std::thread::scope(|s| -> i64 {
        let _a = p("fixture.rs:85:37 closure");
        let ctx_h = s.spawn(|| -> i64 {
            let _a = p("fixture.rs:87:29 closure");
            ctx_scope_e(ctx_s)
        });
        let ctx_j = ctx_h.join();
        ctx_j.unwrap()
    });
    sink(ctx_r);
}

pub fn ctx_thread_c(ctx_src: i64) -> i64 {
    let _a = p("fixture.rs:97:8 ctx_thread_c");
    let x: i64 = 10;
    let y: i64 = ctx_src;
    let h = std::thread::spawn(move || {
        let _a = p("fixture.rs:101:32 closure");
        x.clone()
    });
    let r = h.join();
    let v = r.unwrap();
    v
}

pub fn ctrl_1_thread() {
    let _a = p("fixture.rs:110:8 ctrl_1_thread");
    let ctx_s = source();
    let ctx_h = std::thread::spawn(move || -> i64 {
        let _a = p("fixture.rs:113:36 closure");
        ctx_thread_c(ctx_s)
    });
    let ctx_j = ctx_h.join();
    let ctx_r = ctx_j.unwrap();
    sink(ctx_r);
}

pub fn ctx_mpsc_c(ctx_src: i64) -> i64 {
    let _a = p("fixture.rs:122:8 ctx_mpsc_c");
    let x: i64 = 10;
    let y: i64 = ctx_src;
    let h = std::thread::spawn(move || {
        let _a = p("fixture.rs:126:32 closure");
        x.clone()
    });
    let r = h.join();
    let v = r.unwrap();
    v
}

pub fn ctrl_1_mpsc() {
    let _a = p("fixture.rs:135:8 ctrl_1_mpsc");
    let ctx_s = source();
    let ctx_ch = std::sync::mpsc::channel::<i64>();
    let ctx_tx = ctx_ch.0;
    let ctx_rx = ctx_ch.1;
    let ctx_h = std::thread::spawn(move || {
        let _a = p("fixture.rs:141:36 closure");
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
    let _a = p("fixture.rs:154:8 ctx_scope_c");
    let x: i64 = 10;
    let y: i64 = ctx_src;
    let h = std::thread::spawn(move || {
        let _a = p("fixture.rs:158:32 closure");
        x.clone()
    });
    let r = h.join();
    let v = r.unwrap();
    v
}

pub fn ctrl_1_scope() {
    let _a = p("fixture.rs:167:8 ctrl_1_scope");
    let ctx_s = source();
    let ctx_r = std::thread::scope(|s| -> i64 {
        let _a = p("fixture.rs:170:37 closure");
        let ctx_h = s.spawn(|| -> i64 {
            let _a = p("fixture.rs:172:29 closure");
            ctx_scope_c(ctx_s)
        });
        let ctx_j = ctx_h.join();
        ctx_j.unwrap()
    });
    sink(ctx_r);
}
