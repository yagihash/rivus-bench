use crate::rt::{p, t};

pub fn fixture() {
    let _a = p("fixture.rs:3:8 fixture");
    t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{d, sink, source};

pub fn ctx_thread_e(ctx_src: i64) -> i64 {
    let _a = p("fixture.rs:12:8 ctx_thread_e");
    struct OvS<T> {
        f: T,
        g: T,
    }
    let a = ctx_src;
    let b = 20;
    let mut s = OvS { f: a, g: b };
    s.g = 30;
    let f = s.f.clone();
    let g = s.g.clone();
    let r = if crate::rt::d() { f } else { g };
    r
}

pub fn flow_read_thread() {
    let _a = p("fixture.rs:28:8 flow_read_thread");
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
    struct OvS<T> {
        f: T,
        g: T,
    }
    let a = ctx_src;
    let b = 20;
    let mut s = OvS { f: a, g: b };
    s.g = 30;
    let f = s.f.clone();
    let g = s.g.clone();
    let r = if crate::rt::d() { f } else { g };
    r
}

pub fn flow_read_mpsc() {
    let _a = p("fixture.rs:56:8 flow_read_mpsc");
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
    struct OvS<T> {
        f: T,
        g: T,
    }
    let a = ctx_src;
    let b = 20;
    let mut s = OvS { f: a, g: b };
    s.g = 30;
    let f = s.f.clone();
    let g = s.g.clone();
    let r = if crate::rt::d() { f } else { g };
    r
}

pub fn flow_read_scope() {
    let _a = p("fixture.rs:91:8 flow_read_scope");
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
    struct OvS<T> {
        f: T,
        g: T,
    }
    let a = 10;
    let b = ctx_src;
    let mut s = OvS { f: a, g: b };
    s.g = 30;
    let f = s.f.clone();
    let g = s.g.clone();
    let r = if crate::rt::d() { f } else { g };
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
    struct OvS<T> {
        f: T,
        g: T,
    }
    let a = 10;
    let b = ctx_src;
    let mut s = OvS { f: a, g: b };
    s.g = 30;
    let f = s.f.clone();
    let g = s.g.clone();
    let r = if crate::rt::d() { f } else { g };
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
    struct OvS<T> {
        f: T,
        g: T,
    }
    let a = 10;
    let b = ctx_src;
    let mut s = OvS { f: a, g: b };
    s.g = 30;
    let f = s.f.clone();
    let g = s.g.clone();
    let r = if crate::rt::d() { f } else { g };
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
