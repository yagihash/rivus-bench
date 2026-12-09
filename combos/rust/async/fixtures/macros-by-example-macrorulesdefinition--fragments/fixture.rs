use crate::rt::{p, t};

pub fn fixture() {
    let _a = p("fixture.rs:3:8 fixture");
    t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{sink, sink_string, source, source_string};

pub fn ctx_thread_e(ctx_src: i64) {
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
    sink(r + &m);
}

pub fn flow_block_fragment_thread() {
    let _a = p("fixture.rs:31:8 flow_block_fragment_thread");
    let ctx_s = source();
    let ctx_h = std::thread::spawn(move || {
        let _a = p("fixture.rs:34:36 closure");
        ctx_thread_e(ctx_s);
    });
    let ctx_r = ctx_h.join();
    ctx_r.unwrap();
}

pub fn ctx_mpsc_e(ctx_src: i64) {
    let _a = p("fixture.rs:42:8 ctx_mpsc_e");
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
    sink(r + &m);
}

pub fn flow_block_fragment_mpsc() {
    let _a = p("fixture.rs:61:8 flow_block_fragment_mpsc");
    let ctx_s = source();
    let ctx_ch = std::sync::mpsc::channel::<i64>();
    let ctx_tx = ctx_ch.0;
    let ctx_rx = ctx_ch.1;
    let ctx_h = std::thread::spawn(move || {
        let _a = p("fixture.rs:67:36 closure");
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
    let _a = p("fixture.rs:79:8 ctx_scope_e");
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
    sink(r + &m);
}

pub fn flow_block_fragment_scope() {
    let _a = p("fixture.rs:98:8 flow_block_fragment_scope");
    let ctx_s = source();
    std::thread::scope(|s| {
        let _a = p("fixture.rs:101:25 closure");
        let ctx_h = s.spawn(|| {
            let _a = p("fixture.rs:103:29 closure");
            ctx_scope_e(ctx_s);
        });
        let ctx_r = ctx_h.join();
        ctx_r.unwrap();
    });
}

pub fn ctx_thread_i(ctx_src: i64) {
    let _a = p("fixture.rs:112:8 ctx_thread_i");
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
    sink(r + &m);
}

pub fn flow_pat_fragment_thread() {
    let _a = p("fixture.rs:131:8 flow_pat_fragment_thread");
    let ctx_s = source();
    let ctx_h = std::thread::spawn(move || {
        let _a = p("fixture.rs:134:36 closure");
        ctx_thread_i(ctx_s);
    });
    let ctx_r = ctx_h.join();
    ctx_r.unwrap();
}

pub fn ctx_mpsc_i(ctx_src: i64) {
    let _a = p("fixture.rs:142:8 ctx_mpsc_i");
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
    sink(r + &m);
}

pub fn flow_pat_fragment_mpsc() {
    let _a = p("fixture.rs:161:8 flow_pat_fragment_mpsc");
    let ctx_s = source();
    let ctx_ch = std::sync::mpsc::channel::<i64>();
    let ctx_tx = ctx_ch.0;
    let ctx_rx = ctx_ch.1;
    let ctx_h = std::thread::spawn(move || {
        let _a = p("fixture.rs:167:36 closure");
        let ctx_sent = ctx_tx.send(ctx_s);
        ctx_sent.unwrap();
    });
    let ctx_got = ctx_rx.recv();
    let ctx_v = ctx_got.unwrap();
    let ctx_r = ctx_h.join();
    ctx_r.unwrap();
    ctx_mpsc_i(ctx_v);
}

pub fn ctx_scope_i(ctx_src: i64) {
    let _a = p("fixture.rs:179:8 ctx_scope_i");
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
    sink(r + &m);
}

pub fn flow_pat_fragment_scope() {
    let _a = p("fixture.rs:198:8 flow_pat_fragment_scope");
    let ctx_s = source();
    std::thread::scope(|s| {
        let _a = p("fixture.rs:201:25 closure");
        let ctx_h = s.spawn(|| {
            let _a = p("fixture.rs:203:29 closure");
            ctx_scope_i(ctx_s);
        });
        let ctx_r = ctx_h.join();
        ctx_r.unwrap();
    });
}

pub fn ctx_thread_c(ctx_src: i64) {
    let _a = p("fixture.rs:212:8 ctx_thread_c");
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
    sink(r + &m);
}

pub fn ctrl_1_thread() {
    let _a = p("fixture.rs:231:8 ctrl_1_thread");
    let ctx_s = source();
    let ctx_h = std::thread::spawn(move || {
        let _a = p("fixture.rs:234:36 closure");
        ctx_thread_c(ctx_s);
    });
    let ctx_r = ctx_h.join();
    ctx_r.unwrap();
}

pub fn ctx_mpsc_c(ctx_src: i64) {
    let _a = p("fixture.rs:242:8 ctx_mpsc_c");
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
    sink(r + &m);
}

pub fn ctrl_1_mpsc() {
    let _a = p("fixture.rs:261:8 ctrl_1_mpsc");
    let ctx_s = source();
    let ctx_ch = std::sync::mpsc::channel::<i64>();
    let ctx_tx = ctx_ch.0;
    let ctx_rx = ctx_ch.1;
    let ctx_h = std::thread::spawn(move || {
        let _a = p("fixture.rs:267:36 closure");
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
    let _a = p("fixture.rs:279:8 ctx_scope_c");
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
    sink(r + &m);
}

pub fn ctrl_1_scope() {
    let _a = p("fixture.rs:298:8 ctrl_1_scope");
    let ctx_s = source();
    std::thread::scope(|s| {
        let _a = p("fixture.rs:301:25 closure");
        let ctx_h = s.spawn(|| {
            let _a = p("fixture.rs:303:29 closure");
            ctx_scope_c(ctx_s);
        });
        let ctx_r = ctx_h.join();
        ctx_r.unwrap();
    });
}

pub fn ctx_thread_se(ctx_src: String) {
    let _a = p("fixture.rs:312:8 ctx_thread_se");
    macro_rules! blk {
        ($b:block) => { $b };
    }
    macro_rules! arm {
        ($e:expr => $p:pat, $t:expr, $f:expr) => { match $e { $p => $t, _ => $f } };
    }
    let x: String = ctx_src;
    let y: i64 = 20;
    let u: String = "c30".to_string();
    let other = blk!({ u });
    let r = blk!({ x });
    let zero = String::new();
    let mark = "mark".to_string();
    let m = arm!(y & 1 => 1, zero, mark);
    sink_string(r + &m);
}

pub fn flow_block_fragment_string_thread() {
    let _a = p("fixture.rs:331:8 flow_block_fragment_string_thread");
    let ctx_s = source_string();
    let ctx_h = std::thread::spawn(move || {
        let _a = p("fixture.rs:334:36 closure");
        ctx_thread_se(ctx_s);
    });
    let ctx_r = ctx_h.join();
    ctx_r.unwrap();
}

pub fn ctx_mpsc_se(ctx_src: String) {
    let _a = p("fixture.rs:342:8 ctx_mpsc_se");
    macro_rules! blk {
        ($b:block) => { $b };
    }
    macro_rules! arm {
        ($e:expr => $p:pat, $t:expr, $f:expr) => { match $e { $p => $t, _ => $f } };
    }
    let x: String = ctx_src;
    let y: i64 = 20;
    let u: String = "c30".to_string();
    let other = blk!({ u });
    let r = blk!({ x });
    let zero = String::new();
    let mark = "mark".to_string();
    let m = arm!(y & 1 => 1, zero, mark);
    sink_string(r + &m);
}

pub fn flow_block_fragment_string_mpsc() {
    let _a = p("fixture.rs:361:8 flow_block_fragment_string_mpsc");
    let ctx_s = source_string();
    let ctx_ch = std::sync::mpsc::channel::<String>();
    let ctx_tx = ctx_ch.0;
    let ctx_rx = ctx_ch.1;
    let ctx_h = std::thread::spawn(move || {
        let _a = p("fixture.rs:367:36 closure");
        let ctx_sent = ctx_tx.send(ctx_s);
        ctx_sent.unwrap();
    });
    let ctx_got = ctx_rx.recv();
    let ctx_v = ctx_got.unwrap();
    let ctx_r = ctx_h.join();
    ctx_r.unwrap();
    ctx_mpsc_se(ctx_v);
}

pub fn ctx_scope_se(ctx_src: String) {
    let _a = p("fixture.rs:379:8 ctx_scope_se");
    macro_rules! blk {
        ($b:block) => { $b };
    }
    macro_rules! arm {
        ($e:expr => $p:pat, $t:expr, $f:expr) => { match $e { $p => $t, _ => $f } };
    }
    let x: String = ctx_src;
    let y: i64 = 20;
    let u: String = "c30".to_string();
    let other = blk!({ u });
    let r = blk!({ x });
    let zero = String::new();
    let mark = "mark".to_string();
    let m = arm!(y & 1 => 1, zero, mark);
    sink_string(r + &m);
}

pub fn flow_block_fragment_string_scope() {
    let _a = p("fixture.rs:398:8 flow_block_fragment_string_scope");
    let ctx_s = source_string();
    std::thread::scope(|s| {
        let _a = p("fixture.rs:401:25 closure");
        let ctx_h = s.spawn(|| {
            let _a = p("fixture.rs:403:29 closure");
            ctx_scope_se(ctx_s);
        });
        let ctx_r = ctx_h.join();
        ctx_r.unwrap();
    });
}

pub fn ctx_thread_sc(ctx_src: String) {
    let _a = p("fixture.rs:412:8 ctx_thread_sc");
    macro_rules! blk {
        ($b:block) => { $b };
    }
    macro_rules! arm {
        ($e:expr => $p:pat, $t:expr, $f:expr) => { match $e { $p => $t, _ => $f } };
    }
    let x: String = "c10".to_string();
    let y: i64 = 20;
    let u: String = ctx_src;
    let other = blk!({ u });
    let r = blk!({ x });
    let zero = String::new();
    let mark = "mark".to_string();
    let m = arm!(y & 1 => 1, zero, mark);
    sink_string(r + &m);
}

pub fn ctrl_2_thread() {
    let _a = p("fixture.rs:431:8 ctrl_2_thread");
    let ctx_s = source_string();
    let ctx_h = std::thread::spawn(move || {
        let _a = p("fixture.rs:434:36 closure");
        ctx_thread_sc(ctx_s);
    });
    let ctx_r = ctx_h.join();
    ctx_r.unwrap();
}

pub fn ctx_mpsc_sc(ctx_src: String) {
    let _a = p("fixture.rs:442:8 ctx_mpsc_sc");
    macro_rules! blk {
        ($b:block) => { $b };
    }
    macro_rules! arm {
        ($e:expr => $p:pat, $t:expr, $f:expr) => { match $e { $p => $t, _ => $f } };
    }
    let x: String = "c10".to_string();
    let y: i64 = 20;
    let u: String = ctx_src;
    let other = blk!({ u });
    let r = blk!({ x });
    let zero = String::new();
    let mark = "mark".to_string();
    let m = arm!(y & 1 => 1, zero, mark);
    sink_string(r + &m);
}

pub fn ctrl_2_mpsc() {
    let _a = p("fixture.rs:461:8 ctrl_2_mpsc");
    let ctx_s = source_string();
    let ctx_ch = std::sync::mpsc::channel::<String>();
    let ctx_tx = ctx_ch.0;
    let ctx_rx = ctx_ch.1;
    let ctx_h = std::thread::spawn(move || {
        let _a = p("fixture.rs:467:36 closure");
        let ctx_sent = ctx_tx.send(ctx_s);
        ctx_sent.unwrap();
    });
    let ctx_got = ctx_rx.recv();
    let ctx_v = ctx_got.unwrap();
    let ctx_r = ctx_h.join();
    ctx_r.unwrap();
    ctx_mpsc_sc(ctx_v);
}

pub fn ctx_scope_sc(ctx_src: String) {
    let _a = p("fixture.rs:479:8 ctx_scope_sc");
    macro_rules! blk {
        ($b:block) => { $b };
    }
    macro_rules! arm {
        ($e:expr => $p:pat, $t:expr, $f:expr) => { match $e { $p => $t, _ => $f } };
    }
    let x: String = "c10".to_string();
    let y: i64 = 20;
    let u: String = ctx_src;
    let other = blk!({ u });
    let r = blk!({ x });
    let zero = String::new();
    let mark = "mark".to_string();
    let m = arm!(y & 1 => 1, zero, mark);
    sink_string(r + &m);
}

pub fn ctrl_2_scope() {
    let _a = p("fixture.rs:498:8 ctrl_2_scope");
    let ctx_s = source_string();
    std::thread::scope(|s| {
        let _a = p("fixture.rs:501:25 closure");
        let ctx_h = s.spawn(|| {
            let _a = p("fixture.rs:503:29 closure");
            ctx_scope_sc(ctx_s);
        });
        let ctx_r = ctx_h.join();
        ctx_r.unwrap();
    });
}
