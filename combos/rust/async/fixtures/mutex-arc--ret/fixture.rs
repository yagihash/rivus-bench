use crate::rt::{p, t};

pub fn fixture() {
    let _a = p("fixture.rs:3:8 fixture");
    t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{sink, source};

pub fn ctx_thread_e(ctx_src: i64) -> i64 {
    let _a = p("fixture.rs:12:8 ctx_thread_e");
    use std::sync::{Arc, Mutex};
    let x: i64 = ctx_src;
    let y: i64 = 20;
    let dz = i64::default();
    let m = Mutex::new(dz);
    let shared = Arc::new(m);
    let theirs = Arc::clone(&shared);
    let h = std::thread::spawn(move || {
        let _a = p("fixture.rs:21:32 closure");
        let lk = theirs.lock();
        let mut g = lk.unwrap();
        *g = x;
    });
    let _r = h.join();
    let lk2 = shared.lock();
    let g2 = lk2.unwrap();
    let v = g2.clone();
    v
}

pub fn flow_mutex_store_thread() {
    let _a = p("fixture.rs:34:8 flow_mutex_store_thread");
    let ctx_s = source();
    let ctx_h = std::thread::spawn(move || -> i64 {
        let _a = p("fixture.rs:37:36 closure");
        ctx_thread_e(ctx_s)
    });
    let ctx_j = ctx_h.join();
    let ctx_r = ctx_j.unwrap();
    sink(ctx_r);
}

pub fn ctx_mpsc_e(ctx_src: i64) -> i64 {
    let _a = p("fixture.rs:46:8 ctx_mpsc_e");
    use std::sync::{Arc, Mutex};
    let x: i64 = ctx_src;
    let y: i64 = 20;
    let dz = i64::default();
    let m = Mutex::new(dz);
    let shared = Arc::new(m);
    let theirs = Arc::clone(&shared);
    let h = std::thread::spawn(move || {
        let _a = p("fixture.rs:55:32 closure");
        let lk = theirs.lock();
        let mut g = lk.unwrap();
        *g = x;
    });
    let _r = h.join();
    let lk2 = shared.lock();
    let g2 = lk2.unwrap();
    let v = g2.clone();
    v
}

pub fn flow_mutex_store_mpsc() {
    let _a = p("fixture.rs:68:8 flow_mutex_store_mpsc");
    let ctx_s = source();
    let ctx_ch = std::sync::mpsc::channel::<i64>();
    let ctx_tx = ctx_ch.0;
    let ctx_rx = ctx_ch.1;
    let ctx_h = std::thread::spawn(move || {
        let _a = p("fixture.rs:74:36 closure");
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
    let _a = p("fixture.rs:87:8 ctx_scope_e");
    use std::sync::{Arc, Mutex};
    let x: i64 = ctx_src;
    let y: i64 = 20;
    let dz = i64::default();
    let m = Mutex::new(dz);
    let shared = Arc::new(m);
    let theirs = Arc::clone(&shared);
    let h = std::thread::spawn(move || {
        let _a = p("fixture.rs:96:32 closure");
        let lk = theirs.lock();
        let mut g = lk.unwrap();
        *g = x;
    });
    let _r = h.join();
    let lk2 = shared.lock();
    let g2 = lk2.unwrap();
    let v = g2.clone();
    v
}

pub fn flow_mutex_store_scope() {
    let _a = p("fixture.rs:109:8 flow_mutex_store_scope");
    let ctx_s = source();
    let ctx_r = std::thread::scope(|s| -> i64 {
        let _a = p("fixture.rs:112:37 closure");
        let ctx_h = s.spawn(|| -> i64 {
            let _a = p("fixture.rs:114:29 closure");
            ctx_scope_e(ctx_s)
        });
        let ctx_j = ctx_h.join();
        ctx_j.unwrap()
    });
    sink(ctx_r);
}

pub fn ctx_thread_c(ctx_src: i64) -> i64 {
    let _a = p("fixture.rs:124:8 ctx_thread_c");
    use std::sync::{Arc, Mutex};
    let x: i64 = 10;
    let y: i64 = ctx_src;
    let dz = i64::default();
    let m = Mutex::new(dz);
    let shared = Arc::new(m);
    let theirs = Arc::clone(&shared);
    let h = std::thread::spawn(move || {
        let _a = p("fixture.rs:133:32 closure");
        let lk = theirs.lock();
        let mut g = lk.unwrap();
        *g = x;
    });
    let _r = h.join();
    let lk2 = shared.lock();
    let g2 = lk2.unwrap();
    let v = g2.clone();
    v
}

pub fn ctrl_1_thread() {
    let _a = p("fixture.rs:146:8 ctrl_1_thread");
    let ctx_s = source();
    let ctx_h = std::thread::spawn(move || -> i64 {
        let _a = p("fixture.rs:149:36 closure");
        ctx_thread_c(ctx_s)
    });
    let ctx_j = ctx_h.join();
    let ctx_r = ctx_j.unwrap();
    sink(ctx_r);
}

pub fn ctx_mpsc_c(ctx_src: i64) -> i64 {
    let _a = p("fixture.rs:158:8 ctx_mpsc_c");
    use std::sync::{Arc, Mutex};
    let x: i64 = 10;
    let y: i64 = ctx_src;
    let dz = i64::default();
    let m = Mutex::new(dz);
    let shared = Arc::new(m);
    let theirs = Arc::clone(&shared);
    let h = std::thread::spawn(move || {
        let _a = p("fixture.rs:167:32 closure");
        let lk = theirs.lock();
        let mut g = lk.unwrap();
        *g = x;
    });
    let _r = h.join();
    let lk2 = shared.lock();
    let g2 = lk2.unwrap();
    let v = g2.clone();
    v
}

pub fn ctrl_1_mpsc() {
    let _a = p("fixture.rs:180:8 ctrl_1_mpsc");
    let ctx_s = source();
    let ctx_ch = std::sync::mpsc::channel::<i64>();
    let ctx_tx = ctx_ch.0;
    let ctx_rx = ctx_ch.1;
    let ctx_h = std::thread::spawn(move || {
        let _a = p("fixture.rs:186:36 closure");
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
    let _a = p("fixture.rs:199:8 ctx_scope_c");
    use std::sync::{Arc, Mutex};
    let x: i64 = 10;
    let y: i64 = ctx_src;
    let dz = i64::default();
    let m = Mutex::new(dz);
    let shared = Arc::new(m);
    let theirs = Arc::clone(&shared);
    let h = std::thread::spawn(move || {
        let _a = p("fixture.rs:208:32 closure");
        let lk = theirs.lock();
        let mut g = lk.unwrap();
        *g = x;
    });
    let _r = h.join();
    let lk2 = shared.lock();
    let g2 = lk2.unwrap();
    let v = g2.clone();
    v
}

pub fn ctrl_1_scope() {
    let _a = p("fixture.rs:221:8 ctrl_1_scope");
    let ctx_s = source();
    let ctx_r = std::thread::scope(|s| -> i64 {
        let _a = p("fixture.rs:224:37 closure");
        let ctx_h = s.spawn(|| -> i64 {
            let _a = p("fixture.rs:226:29 closure");
            ctx_scope_c(ctx_s)
        });
        let ctx_j = ctx_h.join();
        ctx_j.unwrap()
    });
    sink(ctx_r);
}
