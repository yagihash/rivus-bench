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
    macro_rules! which {
        ($e:expr) => { -5 };
    }
    let first = which!(y);
    macro_rules! which {
        ($e:expr) => { $e };
    }
    let second = which!(x);
    first + &second
}

pub fn flow_later_definition_thread() {
    let _a = p("fixture.rs:27:8 flow_later_definition_thread");
    let ctx_s = source();
    let ctx_h = std::thread::spawn(move || -> i64 {
        let _a = p("fixture.rs:30:36 closure");
        ctx_thread_e(ctx_s)
    });
    let ctx_j = ctx_h.join();
    let ctx_r = ctx_j.unwrap();
    sink(ctx_r);
}

pub fn ctx_mpsc_e(ctx_src: i64) -> i64 {
    let _a = p("fixture.rs:39:8 ctx_mpsc_e");
    let x: i64 = ctx_src;
    let y: i64 = 20;
    macro_rules! which {
        ($e:expr) => { -5 };
    }
    let first = which!(y);
    macro_rules! which {
        ($e:expr) => { $e };
    }
    let second = which!(x);
    first + &second
}

pub fn flow_later_definition_mpsc() {
    let _a = p("fixture.rs:54:8 flow_later_definition_mpsc");
    let ctx_s = source();
    let ctx_ch = std::sync::mpsc::channel::<i64>();
    let ctx_tx = ctx_ch.0;
    let ctx_rx = ctx_ch.1;
    let ctx_h = std::thread::spawn(move || {
        let _a = p("fixture.rs:60:36 closure");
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
    let _a = p("fixture.rs:73:8 ctx_scope_e");
    let x: i64 = ctx_src;
    let y: i64 = 20;
    macro_rules! which {
        ($e:expr) => { -5 };
    }
    let first = which!(y);
    macro_rules! which {
        ($e:expr) => { $e };
    }
    let second = which!(x);
    first + &second
}

pub fn flow_later_definition_scope() {
    let _a = p("fixture.rs:88:8 flow_later_definition_scope");
    let ctx_s = source();
    let ctx_r = std::thread::scope(|s| -> i64 {
        let _a = p("fixture.rs:91:37 closure");
        let ctx_h = s.spawn(|| -> i64 {
            let _a = p("fixture.rs:93:29 closure");
            ctx_scope_e(ctx_s)
        });
        let ctx_j = ctx_h.join();
        ctx_j.unwrap()
    });
    sink(ctx_r);
}

pub fn ctx_thread_c(ctx_src: i64) -> i64 {
    let _a = p("fixture.rs:103:8 ctx_thread_c");
    let x: i64 = 10;
    let y: i64 = ctx_src;
    macro_rules! which {
        ($e:expr) => { -5 };
    }
    let first = which!(y);
    macro_rules! which {
        ($e:expr) => { $e };
    }
    let second = which!(x);
    first + &second
}

pub fn ctrl_1_thread() {
    let _a = p("fixture.rs:118:8 ctrl_1_thread");
    let ctx_s = source();
    let ctx_h = std::thread::spawn(move || -> i64 {
        let _a = p("fixture.rs:121:36 closure");
        ctx_thread_c(ctx_s)
    });
    let ctx_j = ctx_h.join();
    let ctx_r = ctx_j.unwrap();
    sink(ctx_r);
}

pub fn ctx_mpsc_c(ctx_src: i64) -> i64 {
    let _a = p("fixture.rs:130:8 ctx_mpsc_c");
    let x: i64 = 10;
    let y: i64 = ctx_src;
    macro_rules! which {
        ($e:expr) => { -5 };
    }
    let first = which!(y);
    macro_rules! which {
        ($e:expr) => { $e };
    }
    let second = which!(x);
    first + &second
}

pub fn ctrl_1_mpsc() {
    let _a = p("fixture.rs:145:8 ctrl_1_mpsc");
    let ctx_s = source();
    let ctx_ch = std::sync::mpsc::channel::<i64>();
    let ctx_tx = ctx_ch.0;
    let ctx_rx = ctx_ch.1;
    let ctx_h = std::thread::spawn(move || {
        let _a = p("fixture.rs:151:36 closure");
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
    let _a = p("fixture.rs:164:8 ctx_scope_c");
    let x: i64 = 10;
    let y: i64 = ctx_src;
    macro_rules! which {
        ($e:expr) => { -5 };
    }
    let first = which!(y);
    macro_rules! which {
        ($e:expr) => { $e };
    }
    let second = which!(x);
    first + &second
}

pub fn ctrl_1_scope() {
    let _a = p("fixture.rs:179:8 ctrl_1_scope");
    let ctx_s = source();
    let ctx_r = std::thread::scope(|s| -> i64 {
        let _a = p("fixture.rs:182:37 closure");
        let ctx_h = s.spawn(|| -> i64 {
            let _a = p("fixture.rs:184:29 closure");
            ctx_scope_c(ctx_s)
        });
        let ctx_j = ctx_h.join();
        ctx_j.unwrap()
    });
    sink(ctx_r);
}
