use crate::rt::{p, t};

pub fn fixture() {
    let _a = p("fixture.rs:3:8 fixture");
    t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{d, sink, source};

pub fn ctx_thread_e(ctx_src: i64) -> i64 {
    let _a = p("fixture.rs:12:8 ctx_thread_e");
    let mut o1: Option<i64> = if d() {
        Some(ctx_src)
    } else {
        None
    };
    let o2: Option<i64> = if d() {
        Some(20)
    } else {
        None
    };
    let mut x: i64 = 30;
    let _u: i64 = 40;
    while let Some(a) = o1 && let Some(b) = &o2 {
        x = a + b;
        o1 = None;
    }
    x
}

pub fn flow_chain_first_thread() {
    let _a = p("fixture.rs:33:8 flow_chain_first_thread");
    let ctx_s = source();
    let ctx_h = std::thread::spawn(move || -> i64 {
        let _a = p("fixture.rs:36:36 closure");
        ctx_thread_e(ctx_s)
    });
    let ctx_j = ctx_h.join();
    let ctx_r = ctx_j.unwrap();
    sink(ctx_r);
}

pub fn ctx_mpsc_e(ctx_src: i64) -> i64 {
    let _a = p("fixture.rs:45:8 ctx_mpsc_e");
    let mut o1: Option<i64> = if d() {
        Some(ctx_src)
    } else {
        None
    };
    let o2: Option<i64> = if d() {
        Some(20)
    } else {
        None
    };
    let mut x: i64 = 30;
    let _u: i64 = 40;
    while let Some(a) = o1 && let Some(b) = &o2 {
        x = a + b;
        o1 = None;
    }
    x
}

pub fn flow_chain_first_mpsc() {
    let _a = p("fixture.rs:66:8 flow_chain_first_mpsc");
    let ctx_s = source();
    let ctx_ch = std::sync::mpsc::channel::<i64>();
    let ctx_tx = ctx_ch.0;
    let ctx_rx = ctx_ch.1;
    let ctx_h = std::thread::spawn(move || {
        let _a = p("fixture.rs:72:36 closure");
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
    let _a = p("fixture.rs:85:8 ctx_scope_e");
    let mut o1: Option<i64> = if d() {
        Some(ctx_src)
    } else {
        None
    };
    let o2: Option<i64> = if d() {
        Some(20)
    } else {
        None
    };
    let mut x: i64 = 30;
    let _u: i64 = 40;
    while let Some(a) = o1 && let Some(b) = &o2 {
        x = a + b;
        o1 = None;
    }
    x
}

pub fn flow_chain_first_scope() {
    let _a = p("fixture.rs:106:8 flow_chain_first_scope");
    let ctx_s = source();
    let ctx_r = std::thread::scope(|s| -> i64 {
        let _a = p("fixture.rs:109:37 closure");
        let ctx_h = s.spawn(|| -> i64 {
            let _a = p("fixture.rs:111:29 closure");
            ctx_scope_e(ctx_s)
        });
        let ctx_j = ctx_h.join();
        ctx_j.unwrap()
    });
    sink(ctx_r);
}

pub fn ctx_thread_c(ctx_src: i64) -> i64 {
    let _a = p("fixture.rs:121:8 ctx_thread_c");
    let mut o1: Option<i64> = if d() {
        Some(10)
    } else {
        None
    };
    let o2: Option<i64> = if d() {
        Some(20)
    } else {
        None
    };
    let mut x: i64 = 30;
    let _u: i64 = ctx_src;
    while let Some(a) = o1 && let Some(b) = &o2 {
        x = a + b;
        o1 = None;
    }
    x
}

pub fn ctrl_1_thread() {
    let _a = p("fixture.rs:142:8 ctrl_1_thread");
    let ctx_s = source();
    let ctx_h = std::thread::spawn(move || -> i64 {
        let _a = p("fixture.rs:145:36 closure");
        ctx_thread_c(ctx_s)
    });
    let ctx_j = ctx_h.join();
    let ctx_r = ctx_j.unwrap();
    sink(ctx_r);
}

pub fn ctx_mpsc_c(ctx_src: i64) -> i64 {
    let _a = p("fixture.rs:154:8 ctx_mpsc_c");
    let mut o1: Option<i64> = if d() {
        Some(10)
    } else {
        None
    };
    let o2: Option<i64> = if d() {
        Some(20)
    } else {
        None
    };
    let mut x: i64 = 30;
    let _u: i64 = ctx_src;
    while let Some(a) = o1 && let Some(b) = &o2 {
        x = a + b;
        o1 = None;
    }
    x
}

pub fn ctrl_1_mpsc() {
    let _a = p("fixture.rs:175:8 ctrl_1_mpsc");
    let ctx_s = source();
    let ctx_ch = std::sync::mpsc::channel::<i64>();
    let ctx_tx = ctx_ch.0;
    let ctx_rx = ctx_ch.1;
    let ctx_h = std::thread::spawn(move || {
        let _a = p("fixture.rs:181:36 closure");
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
    let _a = p("fixture.rs:194:8 ctx_scope_c");
    let mut o1: Option<i64> = if d() {
        Some(10)
    } else {
        None
    };
    let o2: Option<i64> = if d() {
        Some(20)
    } else {
        None
    };
    let mut x: i64 = 30;
    let _u: i64 = ctx_src;
    while let Some(a) = o1 && let Some(b) = &o2 {
        x = a + b;
        o1 = None;
    }
    x
}

pub fn ctrl_1_scope() {
    let _a = p("fixture.rs:215:8 ctrl_1_scope");
    let ctx_s = source();
    let ctx_r = std::thread::scope(|s| -> i64 {
        let _a = p("fixture.rs:218:37 closure");
        let ctx_h = s.spawn(|| -> i64 {
            let _a = p("fixture.rs:220:29 closure");
            ctx_scope_c(ctx_s)
        });
        let ctx_j = ctx_h.join();
        ctx_j.unwrap()
    });
    sink(ctx_r);
}
