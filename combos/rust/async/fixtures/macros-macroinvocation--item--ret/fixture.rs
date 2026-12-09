use crate::rt::{p, t};

pub fn fixture() {
    let _a = p("fixture.rs:3:8 fixture");
    t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{sink, source};

pub fn ctx_thread_e(ctx_src: i64) -> i64 {
    let _a = p("fixture.rs:12:8 ctx_thread_e");
    macro_rules! declare {
        ($skip:expr) => {
            fn alpha(n: i64) -> i64 {
                let _a = p("fixture.rs:16:16 alpha");
                n + &-5
            }
        };
    }
    let x: i64 = ctx_src;
    let y: i64 = 20;
    declare!(y);
    let r = alpha(x);
    r
}

pub fn flow_item_call_thread() {
    let _a = p("fixture.rs:29:8 flow_item_call_thread");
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
    macro_rules! declare {
        ($skip:expr) => {
            fn alpha(n: i64) -> i64 {
                let _a = p("fixture.rs:45:16 alpha");
                n + &-5
            }
        };
    }
    let x: i64 = ctx_src;
    let y: i64 = 20;
    declare!(y);
    let r = alpha(x);
    r
}

pub fn flow_item_call_mpsc() {
    let _a = p("fixture.rs:58:8 flow_item_call_mpsc");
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
    macro_rules! declare {
        ($skip:expr) => {
            fn alpha(n: i64) -> i64 {
                let _a = p("fixture.rs:81:16 alpha");
                n + &-5
            }
        };
    }
    let x: i64 = ctx_src;
    let y: i64 = 20;
    declare!(y);
    let r = alpha(x);
    r
}

pub fn flow_item_call_scope() {
    let _a = p("fixture.rs:94:8 flow_item_call_scope");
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
    macro_rules! declare {
        ($skip:expr) => {
            fn alpha(n: i64) -> i64 {
                let _a = p("fixture.rs:113:16 alpha");
                n + &-5
            }
        };
    }
    let x: i64 = 10;
    let y: i64 = ctx_src;
    declare!(y);
    let r = alpha(x);
    r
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
    macro_rules! declare {
        ($skip:expr) => {
            fn alpha(n: i64) -> i64 {
                let _a = p("fixture.rs:142:16 alpha");
                n + &-5
            }
        };
    }
    let x: i64 = 10;
    let y: i64 = ctx_src;
    declare!(y);
    let r = alpha(x);
    r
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
    macro_rules! declare {
        ($skip:expr) => {
            fn alpha(n: i64) -> i64 {
                let _a = p("fixture.rs:178:16 alpha");
                n + &-5
            }
        };
    }
    let x: i64 = 10;
    let y: i64 = ctx_src;
    declare!(y);
    let r = alpha(x);
    r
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
