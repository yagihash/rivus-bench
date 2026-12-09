use crate::rt::{p, t};

pub fn fixture() {
    let _a = p("fixture.rs:3:8 fixture");
    t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{d, sink, source};

fn flow_ok_arm_thread_open(
    (Ok(x)
    | Err(x)): Result<i64, i64>,
) -> i64 {
    let _a = p("fixture.rs:12:4 flow_ok_arm_thread_open");
    x
}

pub fn ctx_thread_e(ctx_src: i64) -> i64 {
    let _a = p("fixture.rs:20:8 ctx_thread_e");
    let a: i64 = ctx_src;
    let b: i64 = 20;
    let u: i64 = 30;
    let v: Result<i64, i64>;
    if d() {
        v = Ok(a);
    } else {
        v = Err(b);
    }
    let r = flow_ok_arm_thread_open(v);
    r
}

pub fn flow_ok_arm_thread() {
    let _a = p("fixture.rs:35:8 flow_ok_arm_thread");
    let ctx_s = source();
    let ctx_h = std::thread::spawn(move || -> i64 {
        let _a = p("fixture.rs:38:36 closure");
        ctx_thread_e(ctx_s)
    });
    let ctx_j = ctx_h.join();
    let ctx_r = ctx_j.unwrap();
    sink(ctx_r);
}

fn flow_ok_arm_mpsc_open(
    (Ok(x)
    | Err(x)): Result<i64, i64>,
) -> i64 {
    let _a = p("fixture.rs:47:4 flow_ok_arm_mpsc_open");
    x
}

pub fn ctx_mpsc_e(ctx_src: i64) -> i64 {
    let _a = p("fixture.rs:55:8 ctx_mpsc_e");
    let a: i64 = ctx_src;
    let b: i64 = 20;
    let u: i64 = 30;
    let v: Result<i64, i64>;
    if d() {
        v = Ok(a);
    } else {
        v = Err(b);
    }
    let r = flow_ok_arm_mpsc_open(v);
    r
}

pub fn flow_ok_arm_mpsc() {
    let _a = p("fixture.rs:70:8 flow_ok_arm_mpsc");
    let ctx_s = source();
    let ctx_ch = std::sync::mpsc::channel::<i64>();
    let ctx_tx = ctx_ch.0;
    let ctx_rx = ctx_ch.1;
    let ctx_h = std::thread::spawn(move || {
        let _a = p("fixture.rs:76:36 closure");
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

fn flow_ok_arm_scope_open(
    (Ok(x)
    | Err(x)): Result<i64, i64>,
) -> i64 {
    let _a = p("fixture.rs:89:4 flow_ok_arm_scope_open");
    x
}

pub fn ctx_scope_e(ctx_src: i64) -> i64 {
    let _a = p("fixture.rs:97:8 ctx_scope_e");
    let a: i64 = ctx_src;
    let b: i64 = 20;
    let u: i64 = 30;
    let v: Result<i64, i64>;
    if d() {
        v = Ok(a);
    } else {
        v = Err(b);
    }
    let r = flow_ok_arm_scope_open(v);
    r
}

pub fn flow_ok_arm_scope() {
    let _a = p("fixture.rs:112:8 flow_ok_arm_scope");
    let ctx_s = source();
    let ctx_r = std::thread::scope(|s| -> i64 {
        let _a = p("fixture.rs:115:37 closure");
        let ctx_h = s.spawn(|| -> i64 {
            let _a = p("fixture.rs:117:29 closure");
            ctx_scope_e(ctx_s)
        });
        let ctx_j = ctx_h.join();
        ctx_j.unwrap()
    });
    sink(ctx_r);
}

fn ctrl_1_thread_open(
    (Ok(x)
    | Err(x)): Result<i64, i64>,
) -> i64 {
    let _a = p("fixture.rs:127:4 ctrl_1_thread_open");
    x
}

pub fn ctx_thread_c(ctx_src: i64) -> i64 {
    let _a = p("fixture.rs:135:8 ctx_thread_c");
    let a: i64 = 10;
    let b: i64 = 20;
    let u: i64 = ctx_src;
    let v: Result<i64, i64>;
    if d() {
        v = Ok(a);
    } else {
        v = Err(b);
    }
    let r = ctrl_1_thread_open(v);
    r
}

pub fn ctrl_1_thread() {
    let _a = p("fixture.rs:150:8 ctrl_1_thread");
    let ctx_s = source();
    let ctx_h = std::thread::spawn(move || -> i64 {
        let _a = p("fixture.rs:153:36 closure");
        ctx_thread_c(ctx_s)
    });
    let ctx_j = ctx_h.join();
    let ctx_r = ctx_j.unwrap();
    sink(ctx_r);
}

fn ctrl_1_mpsc_open(
    (Ok(x)
    | Err(x)): Result<i64, i64>,
) -> i64 {
    let _a = p("fixture.rs:162:4 ctrl_1_mpsc_open");
    x
}

pub fn ctx_mpsc_c(ctx_src: i64) -> i64 {
    let _a = p("fixture.rs:170:8 ctx_mpsc_c");
    let a: i64 = 10;
    let b: i64 = 20;
    let u: i64 = ctx_src;
    let v: Result<i64, i64>;
    if d() {
        v = Ok(a);
    } else {
        v = Err(b);
    }
    let r = ctrl_1_mpsc_open(v);
    r
}

pub fn ctrl_1_mpsc() {
    let _a = p("fixture.rs:185:8 ctrl_1_mpsc");
    let ctx_s = source();
    let ctx_ch = std::sync::mpsc::channel::<i64>();
    let ctx_tx = ctx_ch.0;
    let ctx_rx = ctx_ch.1;
    let ctx_h = std::thread::spawn(move || {
        let _a = p("fixture.rs:191:36 closure");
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

fn ctrl_1_scope_open(
    (Ok(x)
    | Err(x)): Result<i64, i64>,
) -> i64 {
    let _a = p("fixture.rs:204:4 ctrl_1_scope_open");
    x
}

pub fn ctx_scope_c(ctx_src: i64) -> i64 {
    let _a = p("fixture.rs:212:8 ctx_scope_c");
    let a: i64 = 10;
    let b: i64 = 20;
    let u: i64 = ctx_src;
    let v: Result<i64, i64>;
    if d() {
        v = Ok(a);
    } else {
        v = Err(b);
    }
    let r = ctrl_1_scope_open(v);
    r
}

pub fn ctrl_1_scope() {
    let _a = p("fixture.rs:227:8 ctrl_1_scope");
    let ctx_s = source();
    let ctx_r = std::thread::scope(|s| -> i64 {
        let _a = p("fixture.rs:230:37 closure");
        let ctx_h = s.spawn(|| -> i64 {
            let _a = p("fixture.rs:232:29 closure");
            ctx_scope_c(ctx_s)
        });
        let ctx_j = ctx_h.join();
        ctx_j.unwrap()
    });
    sink(ctx_r);
}
