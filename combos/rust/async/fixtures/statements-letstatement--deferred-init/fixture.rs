use crate::rt::{p, t};

pub fn fixture() {
    let _a = p("fixture.rs:3:8 fixture");
    t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{d, sink, sink_string, source, source_string};

pub fn ctx_thread_e(ctx_src: i64) {
    let _a = p("fixture.rs:12:8 ctx_thread_e");
    let x: i64;
    if d() || 30 < 0 {
        x = ctx_src;
    } else {
        x = 20;
    }
    let _u: i64 = 40;
    sink(x);
}

pub fn flow_init_then_thread() {
    let _a = p("fixture.rs:24:8 flow_init_then_thread");
    let ctx_s = source();
    let ctx_h = std::thread::spawn(move || {
        let _a = p("fixture.rs:27:36 closure");
        ctx_thread_e(ctx_s);
    });
    let ctx_r = ctx_h.join();
    ctx_r.unwrap();
}

pub fn ctx_mpsc_e(ctx_src: i64) {
    let _a = p("fixture.rs:35:8 ctx_mpsc_e");
    let x: i64;
    if d() || 30 < 0 {
        x = ctx_src;
    } else {
        x = 20;
    }
    let _u: i64 = 40;
    sink(x);
}

pub fn flow_init_then_mpsc() {
    let _a = p("fixture.rs:47:8 flow_init_then_mpsc");
    let ctx_s = source();
    let ctx_ch = std::sync::mpsc::channel::<i64>();
    let ctx_tx = ctx_ch.0;
    let ctx_rx = ctx_ch.1;
    let ctx_h = std::thread::spawn(move || {
        let _a = p("fixture.rs:53:36 closure");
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
    let _a = p("fixture.rs:65:8 ctx_scope_e");
    let x: i64;
    if d() || 30 < 0 {
        x = ctx_src;
    } else {
        x = 20;
    }
    let _u: i64 = 40;
    sink(x);
}

pub fn flow_init_then_scope() {
    let _a = p("fixture.rs:77:8 flow_init_then_scope");
    let ctx_s = source();
    std::thread::scope(|s| {
        let _a = p("fixture.rs:80:25 closure");
        let ctx_h = s.spawn(|| {
            let _a = p("fixture.rs:82:29 closure");
            ctx_scope_e(ctx_s);
        });
        let ctx_r = ctx_h.join();
        ctx_r.unwrap();
    });
}

pub fn ctx_thread_i(ctx_src: i64) {
    let _a = p("fixture.rs:91:8 ctx_thread_i");
    let x: i64;
    if d() || ctx_src < 0 {
        x = 10;
    } else {
        x = 20;
    }
    let _u: i64 = 40;
    sink(x);
}

pub fn flow_init_cond_thread() {
    let _a = p("fixture.rs:103:8 flow_init_cond_thread");
    let ctx_s = source();
    let ctx_h = std::thread::spawn(move || {
        let _a = p("fixture.rs:106:36 closure");
        ctx_thread_i(ctx_s);
    });
    let ctx_r = ctx_h.join();
    ctx_r.unwrap();
}

pub fn ctx_mpsc_i(ctx_src: i64) {
    let _a = p("fixture.rs:114:8 ctx_mpsc_i");
    let x: i64;
    if d() || ctx_src < 0 {
        x = 10;
    } else {
        x = 20;
    }
    let _u: i64 = 40;
    sink(x);
}

pub fn flow_init_cond_mpsc() {
    let _a = p("fixture.rs:126:8 flow_init_cond_mpsc");
    let ctx_s = source();
    let ctx_ch = std::sync::mpsc::channel::<i64>();
    let ctx_tx = ctx_ch.0;
    let ctx_rx = ctx_ch.1;
    let ctx_h = std::thread::spawn(move || {
        let _a = p("fixture.rs:132:36 closure");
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
    let _a = p("fixture.rs:144:8 ctx_scope_i");
    let x: i64;
    if d() || ctx_src < 0 {
        x = 10;
    } else {
        x = 20;
    }
    let _u: i64 = 40;
    sink(x);
}

pub fn flow_init_cond_scope() {
    let _a = p("fixture.rs:156:8 flow_init_cond_scope");
    let ctx_s = source();
    std::thread::scope(|s| {
        let _a = p("fixture.rs:159:25 closure");
        let ctx_h = s.spawn(|| {
            let _a = p("fixture.rs:161:29 closure");
            ctx_scope_i(ctx_s);
        });
        let ctx_r = ctx_h.join();
        ctx_r.unwrap();
    });
}

pub fn ctx_thread_c(ctx_src: i64) {
    let _a = p("fixture.rs:170:8 ctx_thread_c");
    let x: i64;
    if d() || 30 < 0 {
        x = 10;
    } else {
        x = 20;
    }
    let _u: i64 = ctx_src;
    sink(x);
}

pub fn ctrl_1_thread() {
    let _a = p("fixture.rs:182:8 ctrl_1_thread");
    let ctx_s = source();
    let ctx_h = std::thread::spawn(move || {
        let _a = p("fixture.rs:185:36 closure");
        ctx_thread_c(ctx_s);
    });
    let ctx_r = ctx_h.join();
    ctx_r.unwrap();
}

pub fn ctx_mpsc_c(ctx_src: i64) {
    let _a = p("fixture.rs:193:8 ctx_mpsc_c");
    let x: i64;
    if d() || 30 < 0 {
        x = 10;
    } else {
        x = 20;
    }
    let _u: i64 = ctx_src;
    sink(x);
}

pub fn ctrl_1_mpsc() {
    let _a = p("fixture.rs:205:8 ctrl_1_mpsc");
    let ctx_s = source();
    let ctx_ch = std::sync::mpsc::channel::<i64>();
    let ctx_tx = ctx_ch.0;
    let ctx_rx = ctx_ch.1;
    let ctx_h = std::thread::spawn(move || {
        let _a = p("fixture.rs:211:36 closure");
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
    let _a = p("fixture.rs:223:8 ctx_scope_c");
    let x: i64;
    if d() || 30 < 0 {
        x = 10;
    } else {
        x = 20;
    }
    let _u: i64 = ctx_src;
    sink(x);
}

pub fn ctrl_1_scope() {
    let _a = p("fixture.rs:235:8 ctrl_1_scope");
    let ctx_s = source();
    std::thread::scope(|s| {
        let _a = p("fixture.rs:238:25 closure");
        let ctx_h = s.spawn(|| {
            let _a = p("fixture.rs:240:29 closure");
            ctx_scope_c(ctx_s);
        });
        let ctx_r = ctx_h.join();
        ctx_r.unwrap();
    });
}

pub fn ctx_thread_se(ctx_src: String) {
    let _a = p("fixture.rs:249:8 ctx_thread_se");
    let x: String;
    if d() || 30 < 0 {
        x = ctx_src;
    } else {
        x = "c20".to_string();
    }
    let _u: String = "c40".to_string();
    sink_string(x);
}

pub fn flow_init_then_string_thread() {
    let _a = p("fixture.rs:261:8 flow_init_then_string_thread");
    let ctx_s = source_string();
    let ctx_h = std::thread::spawn(move || {
        let _a = p("fixture.rs:264:36 closure");
        ctx_thread_se(ctx_s);
    });
    let ctx_r = ctx_h.join();
    ctx_r.unwrap();
}

pub fn ctx_mpsc_se(ctx_src: String) {
    let _a = p("fixture.rs:272:8 ctx_mpsc_se");
    let x: String;
    if d() || 30 < 0 {
        x = ctx_src;
    } else {
        x = "c20".to_string();
    }
    let _u: String = "c40".to_string();
    sink_string(x);
}

pub fn flow_init_then_string_mpsc() {
    let _a = p("fixture.rs:284:8 flow_init_then_string_mpsc");
    let ctx_s = source_string();
    let ctx_ch = std::sync::mpsc::channel::<String>();
    let ctx_tx = ctx_ch.0;
    let ctx_rx = ctx_ch.1;
    let ctx_h = std::thread::spawn(move || {
        let _a = p("fixture.rs:290:36 closure");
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
    let _a = p("fixture.rs:302:8 ctx_scope_se");
    let x: String;
    if d() || 30 < 0 {
        x = ctx_src;
    } else {
        x = "c20".to_string();
    }
    let _u: String = "c40".to_string();
    sink_string(x);
}

pub fn flow_init_then_string_scope() {
    let _a = p("fixture.rs:314:8 flow_init_then_string_scope");
    let ctx_s = source_string();
    std::thread::scope(|s| {
        let _a = p("fixture.rs:317:25 closure");
        let ctx_h = s.spawn(|| {
            let _a = p("fixture.rs:319:29 closure");
            ctx_scope_se(ctx_s);
        });
        let ctx_r = ctx_h.join();
        ctx_r.unwrap();
    });
}

pub fn ctx_thread_sc(ctx_src: String) {
    let _a = p("fixture.rs:328:8 ctx_thread_sc");
    let x: String;
    if d() || 30 < 0 {
        x = "c10".to_string();
    } else {
        x = "c20".to_string();
    }
    let _u: String = ctx_src;
    sink_string(x);
}

pub fn ctrl_2_thread() {
    let _a = p("fixture.rs:340:8 ctrl_2_thread");
    let ctx_s = source_string();
    let ctx_h = std::thread::spawn(move || {
        let _a = p("fixture.rs:343:36 closure");
        ctx_thread_sc(ctx_s);
    });
    let ctx_r = ctx_h.join();
    ctx_r.unwrap();
}

pub fn ctx_mpsc_sc(ctx_src: String) {
    let _a = p("fixture.rs:351:8 ctx_mpsc_sc");
    let x: String;
    if d() || 30 < 0 {
        x = "c10".to_string();
    } else {
        x = "c20".to_string();
    }
    let _u: String = ctx_src;
    sink_string(x);
}

pub fn ctrl_2_mpsc() {
    let _a = p("fixture.rs:363:8 ctrl_2_mpsc");
    let ctx_s = source_string();
    let ctx_ch = std::sync::mpsc::channel::<String>();
    let ctx_tx = ctx_ch.0;
    let ctx_rx = ctx_ch.1;
    let ctx_h = std::thread::spawn(move || {
        let _a = p("fixture.rs:369:36 closure");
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
    let _a = p("fixture.rs:381:8 ctx_scope_sc");
    let x: String;
    if d() || 30 < 0 {
        x = "c10".to_string();
    } else {
        x = "c20".to_string();
    }
    let _u: String = ctx_src;
    sink_string(x);
}

pub fn ctrl_2_scope() {
    let _a = p("fixture.rs:393:8 ctrl_2_scope");
    let ctx_s = source_string();
    std::thread::scope(|s| {
        let _a = p("fixture.rs:396:25 closure");
        let ctx_h = s.spawn(|| {
            let _a = p("fixture.rs:398:29 closure");
            ctx_scope_sc(ctx_s);
        });
        let ctx_r = ctx_h.join();
        ctx_r.unwrap();
    });
}
