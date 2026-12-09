use crate::rt::{p, t};

pub fn fixture() {
    let _a = p("fixture.rs:3:8 fixture");
    t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{sink, source};

pub fn ctx_thread_e(ctx_src: i64) {
    let _a = p("fixture.rs:12:8 ctx_thread_e");
    union FlU {
        i: i64,
        u: u64,
    }
    let w = FlU { i: ctx_src };
    let u: i64 = 20;
    let r = unsafe { w.u };
    let s = r as i64;
    sink(s);
}

pub fn flow_overlap_thread() {
    let _a = p("fixture.rs:25:8 flow_overlap_thread");
    let ctx_s = source();
    let ctx_h = std::thread::spawn(move || {
        let _a = p("fixture.rs:28:36 closure");
        ctx_thread_e(ctx_s);
    });
    let ctx_r = ctx_h.join();
    ctx_r.unwrap();
}

pub fn ctx_mpsc_e(ctx_src: i64) {
    let _a = p("fixture.rs:36:8 ctx_mpsc_e");
    union FlU {
        i: i64,
        u: u64,
    }
    let w = FlU { i: ctx_src };
    let u: i64 = 20;
    let r = unsafe { w.u };
    let s = r as i64;
    sink(s);
}

pub fn flow_overlap_mpsc() {
    let _a = p("fixture.rs:49:8 flow_overlap_mpsc");
    let ctx_s = source();
    let ctx_ch = std::sync::mpsc::channel::<i64>();
    let ctx_tx = ctx_ch.0;
    let ctx_rx = ctx_ch.1;
    let ctx_h = std::thread::spawn(move || {
        let _a = p("fixture.rs:55:36 closure");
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
    let _a = p("fixture.rs:67:8 ctx_scope_e");
    union FlU {
        i: i64,
        u: u64,
    }
    let w = FlU { i: ctx_src };
    let u: i64 = 20;
    let r = unsafe { w.u };
    let s = r as i64;
    sink(s);
}

pub fn flow_overlap_scope() {
    let _a = p("fixture.rs:80:8 flow_overlap_scope");
    let ctx_s = source();
    std::thread::scope(|s| {
        let _a = p("fixture.rs:83:25 closure");
        let ctx_h = s.spawn(|| {
            let _a = p("fixture.rs:85:29 closure");
            ctx_scope_e(ctx_s);
        });
        let ctx_r = ctx_h.join();
        ctx_r.unwrap();
    });
}

pub fn ctx_thread_c(ctx_src: i64) {
    let _a = p("fixture.rs:94:8 ctx_thread_c");
    union FlU {
        i: i64,
        u: u64,
    }
    let w = FlU { i: 10 };
    let u: i64 = ctx_src;
    let r = unsafe { w.u };
    let s = r as i64;
    sink(s);
}

pub fn ctrl_1_thread() {
    let _a = p("fixture.rs:107:8 ctrl_1_thread");
    let ctx_s = source();
    let ctx_h = std::thread::spawn(move || {
        let _a = p("fixture.rs:110:36 closure");
        ctx_thread_c(ctx_s);
    });
    let ctx_r = ctx_h.join();
    ctx_r.unwrap();
}

pub fn ctx_mpsc_c(ctx_src: i64) {
    let _a = p("fixture.rs:118:8 ctx_mpsc_c");
    union FlU {
        i: i64,
        u: u64,
    }
    let w = FlU { i: 10 };
    let u: i64 = ctx_src;
    let r = unsafe { w.u };
    let s = r as i64;
    sink(s);
}

pub fn ctrl_1_mpsc() {
    let _a = p("fixture.rs:131:8 ctrl_1_mpsc");
    let ctx_s = source();
    let ctx_ch = std::sync::mpsc::channel::<i64>();
    let ctx_tx = ctx_ch.0;
    let ctx_rx = ctx_ch.1;
    let ctx_h = std::thread::spawn(move || {
        let _a = p("fixture.rs:137:36 closure");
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
    let _a = p("fixture.rs:149:8 ctx_scope_c");
    union FlU {
        i: i64,
        u: u64,
    }
    let w = FlU { i: 10 };
    let u: i64 = ctx_src;
    let r = unsafe { w.u };
    let s = r as i64;
    sink(s);
}

pub fn ctrl_1_scope() {
    let _a = p("fixture.rs:162:8 ctrl_1_scope");
    let ctx_s = source();
    std::thread::scope(|s| {
        let _a = p("fixture.rs:165:25 closure");
        let ctx_h = s.spawn(|| {
            let _a = p("fixture.rs:167:29 closure");
            ctx_scope_c(ctx_s);
        });
        let ctx_r = ctx_h.join();
        ctx_r.unwrap();
    });
}
