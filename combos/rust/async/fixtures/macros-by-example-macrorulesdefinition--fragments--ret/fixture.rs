use crate::rt::{p, t};

pub fn fixture() {
    let _a = p("fixture.rs:3:8 fixture");
    t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{sink, source};

pub fn ctx_thread_e(ctx_src: i64) -> i64 {
    let _a = p("fixture.rs:12:8 ctx_thread_e");
    macro_rules! blk {
        ($b:block) => { $b };
    }
    macro_rules! arm {
        ($e:expr => $p:pat, $t:expr, $f:expr) => { match $e { $p => $t, _ => $f } };
    }
    let x: i64 = ctx_src;
    let y: i64 = 20;
    let u: i64 = 30;
    let other = blk!({ u });
    let r = blk!({ x });
    let zero = 0;
    let mark = -5;
    let m = arm!(y & 1 => 1, zero, mark);
    r + &m
}

pub fn flow_block_fragment_thread() {
    let _a = p("fixture.rs:31:8 flow_block_fragment_thread");
    let ctx_s = source();
    let ctx_h = std::thread::spawn(move || -> i64 {
        let _a = p("fixture.rs:34:36 closure");
        ctx_thread_e(ctx_s)
    });
    let ctx_j = ctx_h.join();
    let ctx_r = ctx_j.unwrap();
    sink(ctx_r);
}

pub fn ctx_mpsc_e(ctx_src: i64) -> i64 {
    let _a = p("fixture.rs:43:8 ctx_mpsc_e");
    macro_rules! blk {
        ($b:block) => { $b };
    }
    macro_rules! arm {
        ($e:expr => $p:pat, $t:expr, $f:expr) => { match $e { $p => $t, _ => $f } };
    }
    let x: i64 = ctx_src;
    let y: i64 = 20;
    let u: i64 = 30;
    let other = blk!({ u });
    let r = blk!({ x });
    let zero = 0;
    let mark = -5;
    let m = arm!(y & 1 => 1, zero, mark);
    r + &m
}

pub fn flow_block_fragment_mpsc() {
    let _a = p("fixture.rs:62:8 flow_block_fragment_mpsc");
    let ctx_s = source();
    let ctx_ch = std::sync::mpsc::channel::<i64>();
    let ctx_tx = ctx_ch.0;
    let ctx_rx = ctx_ch.1;
    let ctx_h = std::thread::spawn(move || {
        let _a = p("fixture.rs:68:36 closure");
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
    let _a = p("fixture.rs:81:8 ctx_scope_e");
    macro_rules! blk {
        ($b:block) => { $b };
    }
    macro_rules! arm {
        ($e:expr => $p:pat, $t:expr, $f:expr) => { match $e { $p => $t, _ => $f } };
    }
    let x: i64 = ctx_src;
    let y: i64 = 20;
    let u: i64 = 30;
    let other = blk!({ u });
    let r = blk!({ x });
    let zero = 0;
    let mark = -5;
    let m = arm!(y & 1 => 1, zero, mark);
    r + &m
}

pub fn flow_block_fragment_scope() {
    let _a = p("fixture.rs:100:8 flow_block_fragment_scope");
    let ctx_s = source();
    let ctx_r = std::thread::scope(|s| -> i64 {
        let _a = p("fixture.rs:103:37 closure");
        let ctx_h = s.spawn(|| -> i64 {
            let _a = p("fixture.rs:105:29 closure");
            ctx_scope_e(ctx_s)
        });
        let ctx_j = ctx_h.join();
        ctx_j.unwrap()
    });
    sink(ctx_r);
}

pub fn ctx_thread_i(ctx_src: i64) -> i64 {
    let _a = p("fixture.rs:115:8 ctx_thread_i");
    macro_rules! blk {
        ($b:block) => { $b };
    }
    macro_rules! arm {
        ($e:expr => $p:pat, $t:expr, $f:expr) => { match $e { $p => $t, _ => $f } };
    }
    let x: i64 = 10;
    let y: i64 = ctx_src;
    let u: i64 = 30;
    let other = blk!({ u });
    let r = blk!({ x });
    let zero = 0;
    let mark = -5;
    let m = arm!(y & 1 => 1, zero, mark);
    r + &m
}

pub fn flow_pat_fragment_thread() {
    let _a = p("fixture.rs:134:8 flow_pat_fragment_thread");
    let ctx_s = source();
    let ctx_h = std::thread::spawn(move || -> i64 {
        let _a = p("fixture.rs:137:36 closure");
        ctx_thread_i(ctx_s)
    });
    let ctx_j = ctx_h.join();
    let ctx_r = ctx_j.unwrap();
    sink(ctx_r);
}

pub fn ctx_mpsc_i(ctx_src: i64) -> i64 {
    let _a = p("fixture.rs:146:8 ctx_mpsc_i");
    macro_rules! blk {
        ($b:block) => { $b };
    }
    macro_rules! arm {
        ($e:expr => $p:pat, $t:expr, $f:expr) => { match $e { $p => $t, _ => $f } };
    }
    let x: i64 = 10;
    let y: i64 = ctx_src;
    let u: i64 = 30;
    let other = blk!({ u });
    let r = blk!({ x });
    let zero = 0;
    let mark = -5;
    let m = arm!(y & 1 => 1, zero, mark);
    r + &m
}

pub fn flow_pat_fragment_mpsc() {
    let _a = p("fixture.rs:165:8 flow_pat_fragment_mpsc");
    let ctx_s = source();
    let ctx_ch = std::sync::mpsc::channel::<i64>();
    let ctx_tx = ctx_ch.0;
    let ctx_rx = ctx_ch.1;
    let ctx_h = std::thread::spawn(move || {
        let _a = p("fixture.rs:171:36 closure");
        let ctx_v = ctx_mpsc_i(ctx_s);
        let ctx_sent = ctx_tx.send(ctx_v);
        ctx_sent.unwrap();
    });
    let ctx_got = ctx_rx.recv();
    let ctx_r = ctx_got.unwrap();
    let ctx_j = ctx_h.join();
    ctx_j.unwrap();
    sink(ctx_r);
}

pub fn ctx_scope_i(ctx_src: i64) -> i64 {
    let _a = p("fixture.rs:184:8 ctx_scope_i");
    macro_rules! blk {
        ($b:block) => { $b };
    }
    macro_rules! arm {
        ($e:expr => $p:pat, $t:expr, $f:expr) => { match $e { $p => $t, _ => $f } };
    }
    let x: i64 = 10;
    let y: i64 = ctx_src;
    let u: i64 = 30;
    let other = blk!({ u });
    let r = blk!({ x });
    let zero = 0;
    let mark = -5;
    let m = arm!(y & 1 => 1, zero, mark);
    r + &m
}

pub fn flow_pat_fragment_scope() {
    let _a = p("fixture.rs:203:8 flow_pat_fragment_scope");
    let ctx_s = source();
    let ctx_r = std::thread::scope(|s| -> i64 {
        let _a = p("fixture.rs:206:37 closure");
        let ctx_h = s.spawn(|| -> i64 {
            let _a = p("fixture.rs:208:29 closure");
            ctx_scope_i(ctx_s)
        });
        let ctx_j = ctx_h.join();
        ctx_j.unwrap()
    });
    sink(ctx_r);
}

pub fn ctx_thread_c(ctx_src: i64) -> i64 {
    let _a = p("fixture.rs:218:8 ctx_thread_c");
    macro_rules! blk {
        ($b:block) => { $b };
    }
    macro_rules! arm {
        ($e:expr => $p:pat, $t:expr, $f:expr) => { match $e { $p => $t, _ => $f } };
    }
    let x: i64 = 10;
    let y: i64 = 20;
    let u: i64 = ctx_src;
    let other = blk!({ u });
    let r = blk!({ x });
    let zero = 0;
    let mark = -5;
    let m = arm!(y & 1 => 1, zero, mark);
    r + &m
}

pub fn ctrl_1_thread() {
    let _a = p("fixture.rs:237:8 ctrl_1_thread");
    let ctx_s = source();
    let ctx_h = std::thread::spawn(move || -> i64 {
        let _a = p("fixture.rs:240:36 closure");
        ctx_thread_c(ctx_s)
    });
    let ctx_j = ctx_h.join();
    let ctx_r = ctx_j.unwrap();
    sink(ctx_r);
}

pub fn ctx_mpsc_c(ctx_src: i64) -> i64 {
    let _a = p("fixture.rs:249:8 ctx_mpsc_c");
    macro_rules! blk {
        ($b:block) => { $b };
    }
    macro_rules! arm {
        ($e:expr => $p:pat, $t:expr, $f:expr) => { match $e { $p => $t, _ => $f } };
    }
    let x: i64 = 10;
    let y: i64 = 20;
    let u: i64 = ctx_src;
    let other = blk!({ u });
    let r = blk!({ x });
    let zero = 0;
    let mark = -5;
    let m = arm!(y & 1 => 1, zero, mark);
    r + &m
}

pub fn ctrl_1_mpsc() {
    let _a = p("fixture.rs:268:8 ctrl_1_mpsc");
    let ctx_s = source();
    let ctx_ch = std::sync::mpsc::channel::<i64>();
    let ctx_tx = ctx_ch.0;
    let ctx_rx = ctx_ch.1;
    let ctx_h = std::thread::spawn(move || {
        let _a = p("fixture.rs:274:36 closure");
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
    let _a = p("fixture.rs:287:8 ctx_scope_c");
    macro_rules! blk {
        ($b:block) => { $b };
    }
    macro_rules! arm {
        ($e:expr => $p:pat, $t:expr, $f:expr) => { match $e { $p => $t, _ => $f } };
    }
    let x: i64 = 10;
    let y: i64 = 20;
    let u: i64 = ctx_src;
    let other = blk!({ u });
    let r = blk!({ x });
    let zero = 0;
    let mark = -5;
    let m = arm!(y & 1 => 1, zero, mark);
    r + &m
}

pub fn ctrl_1_scope() {
    let _a = p("fixture.rs:306:8 ctrl_1_scope");
    let ctx_s = source();
    let ctx_r = std::thread::scope(|s| -> i64 {
        let _a = p("fixture.rs:309:37 closure");
        let ctx_h = s.spawn(|| -> i64 {
            let _a = p("fixture.rs:311:29 closure");
            ctx_scope_c(ctx_s)
        });
        let ctx_j = ctx_h.join();
        ctx_j.unwrap()
    });
    sink(ctx_r);
}
