use crate::rt::{p, t};

pub fn fixture() {
    let _a = p("fixture.rs:3:8 fixture");
    t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{d, sink, source};

pub fn ctx_thread_e(ctx_src: i64) -> i64 {
    let _a = p("fixture.rs:12:8 ctx_thread_e");
    let a1: i64 = ctx_src;
    let b1: i64 = 20;
    let mut o1: Option<i64> = if d() {
        Some(a1)
    } else {
        None
    };
    let o2: Option<i64> = if d() {
        Some(b1)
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
    let _a = p("fixture.rs:35:8 flow_chain_first_thread");
    let ctx_s = source();
    let ctx_h = std::thread::spawn(move || -> i64 {
        let _a = p("fixture.rs:38:36 closure");
        ctx_thread_e(ctx_s)
    });
    let ctx_j = ctx_h.join();
    let ctx_r = ctx_j.unwrap();
    sink(ctx_r);
}

pub fn ctx_mpsc_e(ctx_src: i64) -> i64 {
    let _a = p("fixture.rs:47:8 ctx_mpsc_e");
    let a1: i64 = ctx_src;
    let b1: i64 = 20;
    let mut o1: Option<i64> = if d() {
        Some(a1)
    } else {
        None
    };
    let o2: Option<i64> = if d() {
        Some(b1)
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
    let _a = p("fixture.rs:70:8 flow_chain_first_mpsc");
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

pub fn ctx_scope_e(ctx_src: i64) -> i64 {
    let _a = p("fixture.rs:89:8 ctx_scope_e");
    let a1: i64 = ctx_src;
    let b1: i64 = 20;
    let mut o1: Option<i64> = if d() {
        Some(a1)
    } else {
        None
    };
    let o2: Option<i64> = if d() {
        Some(b1)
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
    let _a = p("fixture.rs:112:8 flow_chain_first_scope");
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

pub fn ctx_thread_c(ctx_src: i64) -> i64 {
    let _a = p("fixture.rs:127:8 ctx_thread_c");
    let a1: i64 = 10;
    let b1: i64 = 20;
    let mut o1: Option<i64> = if d() {
        Some(a1)
    } else {
        None
    };
    let o2: Option<i64> = if d() {
        Some(b1)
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

pub fn ctx_mpsc_c(ctx_src: i64) -> i64 {
    let _a = p("fixture.rs:162:8 ctx_mpsc_c");
    let a1: i64 = 10;
    let b1: i64 = 20;
    let mut o1: Option<i64> = if d() {
        Some(a1)
    } else {
        None
    };
    let o2: Option<i64> = if d() {
        Some(b1)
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

pub fn ctx_scope_c(ctx_src: i64) -> i64 {
    let _a = p("fixture.rs:204:8 ctx_scope_c");
    let a1: i64 = 10;
    let b1: i64 = 20;
    let mut o1: Option<i64> = if d() {
        Some(a1)
    } else {
        None
    };
    let o2: Option<i64> = if d() {
        Some(b1)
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
