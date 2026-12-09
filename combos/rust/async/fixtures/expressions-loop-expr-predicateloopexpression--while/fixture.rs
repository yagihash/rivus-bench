use crate::rt::{p, t};

pub fn fixture() {
    let _a = p("fixture.rs:3:8 fixture");
    t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{d, sink, sink_string, source, source_string};

pub fn ctx_thread_e(ctx_src: i64) {
    let _a = p("fixture.rs:12:8 ctx_thread_e");
    let n: i64 = if d() || 30 < 0 {
        0
    } else {
        2
    };
    let mut x: i64 = 20;
    let _u: i64 = 40;
    let mut i: i64 = 0;
    while i < n {
        x = ctx_src;
        i += 1;
    }
    sink(x);
}

pub fn flow_while_body_thread() {
    let _a = p("fixture.rs:29:8 flow_while_body_thread");
    let ctx_s = source();
    let ctx_h = std::thread::spawn(move || {
        let _a = p("fixture.rs:32:36 closure");
        ctx_thread_e(ctx_s);
    });
    let ctx_r = ctx_h.join();
    ctx_r.unwrap();
}

pub fn ctx_mpsc_e(ctx_src: i64) {
    let _a = p("fixture.rs:40:8 ctx_mpsc_e");
    let n: i64 = if d() || 30 < 0 {
        0
    } else {
        2
    };
    let mut x: i64 = 20;
    let _u: i64 = 40;
    let mut i: i64 = 0;
    while i < n {
        x = ctx_src;
        i += 1;
    }
    sink(x);
}

pub fn flow_while_body_mpsc() {
    let _a = p("fixture.rs:57:8 flow_while_body_mpsc");
    let ctx_s = source();
    let ctx_ch = std::sync::mpsc::channel::<i64>();
    let ctx_tx = ctx_ch.0;
    let ctx_rx = ctx_ch.1;
    let ctx_h = std::thread::spawn(move || {
        let _a = p("fixture.rs:63:36 closure");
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
    let _a = p("fixture.rs:75:8 ctx_scope_e");
    let n: i64 = if d() || 30 < 0 {
        0
    } else {
        2
    };
    let mut x: i64 = 20;
    let _u: i64 = 40;
    let mut i: i64 = 0;
    while i < n {
        x = ctx_src;
        i += 1;
    }
    sink(x);
}

pub fn flow_while_body_scope() {
    let _a = p("fixture.rs:92:8 flow_while_body_scope");
    let ctx_s = source();
    std::thread::scope(|s| {
        let _a = p("fixture.rs:95:25 closure");
        let ctx_h = s.spawn(|| {
            let _a = p("fixture.rs:97:29 closure");
            ctx_scope_e(ctx_s);
        });
        let ctx_r = ctx_h.join();
        ctx_r.unwrap();
    });
}

pub fn ctx_thread_i(ctx_src: i64) {
    let _a = p("fixture.rs:106:8 ctx_thread_i");
    let n: i64 = if d() || ctx_src < 0 {
        0
    } else {
        2
    };
    let mut x: i64 = 20;
    let _u: i64 = 40;
    let mut i: i64 = 0;
    while i < n {
        x = 10;
        i += 1;
    }
    sink(x);
}

pub fn flow_while_cond_thread() {
    let _a = p("fixture.rs:123:8 flow_while_cond_thread");
    let ctx_s = source();
    let ctx_h = std::thread::spawn(move || {
        let _a = p("fixture.rs:126:36 closure");
        ctx_thread_i(ctx_s);
    });
    let ctx_r = ctx_h.join();
    ctx_r.unwrap();
}

pub fn ctx_mpsc_i(ctx_src: i64) {
    let _a = p("fixture.rs:134:8 ctx_mpsc_i");
    let n: i64 = if d() || ctx_src < 0 {
        0
    } else {
        2
    };
    let mut x: i64 = 20;
    let _u: i64 = 40;
    let mut i: i64 = 0;
    while i < n {
        x = 10;
        i += 1;
    }
    sink(x);
}

pub fn flow_while_cond_mpsc() {
    let _a = p("fixture.rs:151:8 flow_while_cond_mpsc");
    let ctx_s = source();
    let ctx_ch = std::sync::mpsc::channel::<i64>();
    let ctx_tx = ctx_ch.0;
    let ctx_rx = ctx_ch.1;
    let ctx_h = std::thread::spawn(move || {
        let _a = p("fixture.rs:157:36 closure");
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
    let _a = p("fixture.rs:169:8 ctx_scope_i");
    let n: i64 = if d() || ctx_src < 0 {
        0
    } else {
        2
    };
    let mut x: i64 = 20;
    let _u: i64 = 40;
    let mut i: i64 = 0;
    while i < n {
        x = 10;
        i += 1;
    }
    sink(x);
}

pub fn flow_while_cond_scope() {
    let _a = p("fixture.rs:186:8 flow_while_cond_scope");
    let ctx_s = source();
    std::thread::scope(|s| {
        let _a = p("fixture.rs:189:25 closure");
        let ctx_h = s.spawn(|| {
            let _a = p("fixture.rs:191:29 closure");
            ctx_scope_i(ctx_s);
        });
        let ctx_r = ctx_h.join();
        ctx_r.unwrap();
    });
}

pub fn ctx_thread_c(ctx_src: i64) {
    let _a = p("fixture.rs:200:8 ctx_thread_c");
    let n: i64 = if d() || 30 < 0 {
        0
    } else {
        2
    };
    let mut x: i64 = 20;
    let _u: i64 = ctx_src;
    let mut i: i64 = 0;
    while i < n {
        x = 10;
        i += 1;
    }
    sink(x);
}

pub fn ctrl_1_thread() {
    let _a = p("fixture.rs:217:8 ctrl_1_thread");
    let ctx_s = source();
    let ctx_h = std::thread::spawn(move || {
        let _a = p("fixture.rs:220:36 closure");
        ctx_thread_c(ctx_s);
    });
    let ctx_r = ctx_h.join();
    ctx_r.unwrap();
}

pub fn ctx_mpsc_c(ctx_src: i64) {
    let _a = p("fixture.rs:228:8 ctx_mpsc_c");
    let n: i64 = if d() || 30 < 0 {
        0
    } else {
        2
    };
    let mut x: i64 = 20;
    let _u: i64 = ctx_src;
    let mut i: i64 = 0;
    while i < n {
        x = 10;
        i += 1;
    }
    sink(x);
}

pub fn ctrl_1_mpsc() {
    let _a = p("fixture.rs:245:8 ctrl_1_mpsc");
    let ctx_s = source();
    let ctx_ch = std::sync::mpsc::channel::<i64>();
    let ctx_tx = ctx_ch.0;
    let ctx_rx = ctx_ch.1;
    let ctx_h = std::thread::spawn(move || {
        let _a = p("fixture.rs:251:36 closure");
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
    let _a = p("fixture.rs:263:8 ctx_scope_c");
    let n: i64 = if d() || 30 < 0 {
        0
    } else {
        2
    };
    let mut x: i64 = 20;
    let _u: i64 = ctx_src;
    let mut i: i64 = 0;
    while i < n {
        x = 10;
        i += 1;
    }
    sink(x);
}

pub fn ctrl_1_scope() {
    let _a = p("fixture.rs:280:8 ctrl_1_scope");
    let ctx_s = source();
    std::thread::scope(|s| {
        let _a = p("fixture.rs:283:25 closure");
        let ctx_h = s.spawn(|| {
            let _a = p("fixture.rs:285:29 closure");
            ctx_scope_c(ctx_s);
        });
        let ctx_r = ctx_h.join();
        ctx_r.unwrap();
    });
}

pub fn ctx_thread_sc(ctx_src: String) {
    let _a = p("fixture.rs:294:8 ctx_thread_sc");
    let n: i64 = if d() || 30 < 0 {
        0
    } else {
        2
    };
    let mut x: String = "c20".to_string();
    let _u: String = ctx_src;
    let mut i: i64 = 0;
    while i < n {
        x = "c10".to_string();
        i += 1;
    }
    sink_string(x);
}

pub fn ctrl_2_thread() {
    let _a = p("fixture.rs:311:8 ctrl_2_thread");
    let ctx_s = source_string();
    let ctx_h = std::thread::spawn(move || {
        let _a = p("fixture.rs:314:36 closure");
        ctx_thread_sc(ctx_s);
    });
    let ctx_r = ctx_h.join();
    ctx_r.unwrap();
}

pub fn ctx_mpsc_sc(ctx_src: String) {
    let _a = p("fixture.rs:322:8 ctx_mpsc_sc");
    let n: i64 = if d() || 30 < 0 {
        0
    } else {
        2
    };
    let mut x: String = "c20".to_string();
    let _u: String = ctx_src;
    let mut i: i64 = 0;
    while i < n {
        x = "c10".to_string();
        i += 1;
    }
    sink_string(x);
}

pub fn ctrl_2_mpsc() {
    let _a = p("fixture.rs:339:8 ctrl_2_mpsc");
    let ctx_s = source_string();
    let ctx_ch = std::sync::mpsc::channel::<String>();
    let ctx_tx = ctx_ch.0;
    let ctx_rx = ctx_ch.1;
    let ctx_h = std::thread::spawn(move || {
        let _a = p("fixture.rs:345:36 closure");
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
    let _a = p("fixture.rs:357:8 ctx_scope_sc");
    let n: i64 = if d() || 30 < 0 {
        0
    } else {
        2
    };
    let mut x: String = "c20".to_string();
    let _u: String = ctx_src;
    let mut i: i64 = 0;
    while i < n {
        x = "c10".to_string();
        i += 1;
    }
    sink_string(x);
}

pub fn ctrl_2_scope() {
    let _a = p("fixture.rs:374:8 ctrl_2_scope");
    let ctx_s = source_string();
    std::thread::scope(|s| {
        let _a = p("fixture.rs:377:25 closure");
        let ctx_h = s.spawn(|| {
            let _a = p("fixture.rs:379:29 closure");
            ctx_scope_sc(ctx_s);
        });
        let ctx_r = ctx_h.join();
        ctx_r.unwrap();
    });
}
