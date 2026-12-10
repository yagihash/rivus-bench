use crate::rt::{p, t};

pub fn fixture() {
    let _a = p("fixture.rs:3:8 fixture");
    t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{sink, source};

pub fn ctx_thread_e(ctx_src: i64) -> i64 {
    let _a = p("fixture.rs:12:8 ctx_thread_e");
    fn ov_first<T>(a: T, _b: T) -> T {
        let _a = p("fixture.rs:14:8 ov_first");
        a
    }
    let a: i64 = ctx_src;
    let b: i64 = 20;
    let apply = |f: fn(i64, i64) -> i64, x: i64, y: i64| {
        let _a = p("fixture.rs:20:17 closure");
        f(x, y)
    };
    let r = apply(ov_first, a, b);
    r
}

pub fn flow_arg_thread() {
    let _a = p("fixture.rs:28:8 flow_arg_thread");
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
    fn ov_first<T>(a: T, _b: T) -> T {
        let _a = p("fixture.rs:42:8 ov_first");
        a
    }
    let a: i64 = ctx_src;
    let b: i64 = 20;
    let apply = |f: fn(i64, i64) -> i64, x: i64, y: i64| {
        let _a = p("fixture.rs:48:17 closure");
        f(x, y)
    };
    let r = apply(ov_first, a, b);
    r
}

pub fn flow_arg_mpsc() {
    let _a = p("fixture.rs:56:8 flow_arg_mpsc");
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
    fn ov_first<T>(a: T, _b: T) -> T {
        let _a = p("fixture.rs:77:8 ov_first");
        a
    }
    let a: i64 = ctx_src;
    let b: i64 = 20;
    let apply = |f: fn(i64, i64) -> i64, x: i64, y: i64| {
        let _a = p("fixture.rs:83:17 closure");
        f(x, y)
    };
    let r = apply(ov_first, a, b);
    r
}

pub fn flow_arg_scope() {
    let _a = p("fixture.rs:91:8 flow_arg_scope");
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
    fn ov_first<T>(a: T, _b: T) -> T {
        let _a = p("fixture.rs:108:8 ov_first");
        a
    }
    let a: i64 = 10;
    let b: i64 = ctx_src;
    let apply = |f: fn(i64, i64) -> i64, x: i64, y: i64| {
        let _a = p("fixture.rs:114:17 closure");
        f(x, y)
    };
    let r = apply(ov_first, a, b);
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
    fn ov_first<T>(a: T, _b: T) -> T {
        let _a = p("fixture.rs:136:8 ov_first");
        a
    }
    let a: i64 = 10;
    let b: i64 = ctx_src;
    let apply = |f: fn(i64, i64) -> i64, x: i64, y: i64| {
        let _a = p("fixture.rs:142:17 closure");
        f(x, y)
    };
    let r = apply(ov_first, a, b);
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
    fn ov_first<T>(a: T, _b: T) -> T {
        let _a = p("fixture.rs:171:8 ov_first");
        a
    }
    let a: i64 = 10;
    let b: i64 = ctx_src;
    let apply = |f: fn(i64, i64) -> i64, x: i64, y: i64| {
        let _a = p("fixture.rs:177:17 closure");
        f(x, y)
    };
    let r = apply(ov_first, a, b);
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
