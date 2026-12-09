use crate::rt::{p, t};

pub fn fixture() {
    let _a = p("fixture.rs:3:8 fixture");
    t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{d, sink, sink_string, source, source_string};

pub fn ctx_thread_e(ctx_src: i64) {
    let _a = p("fixture.rs:12:8 ctx_thread_e");
    let g: i64 = if d() {
        30
    } else {
        -5
    };
    let x: i64 = match 5 {
        _ if g >= 0 => ctx_src,
        _ => 20,
    };
    let _u: i64 = 40;
    sink(x);
}

pub fn flow_guard_pass_thread() {
    let _a = p("fixture.rs:27:8 flow_guard_pass_thread");
    let ctx_s = source();
    let ctx_h = std::thread::spawn(move || {
        let _a = p("fixture.rs:30:36 closure");
        ctx_thread_e(ctx_s);
    });
    let ctx_r = ctx_h.join();
    ctx_r.unwrap();
}

pub fn ctx_mpsc_e(ctx_src: i64) {
    let _a = p("fixture.rs:38:8 ctx_mpsc_e");
    let g: i64 = if d() {
        30
    } else {
        -5
    };
    let x: i64 = match 5 {
        _ if g >= 0 => ctx_src,
        _ => 20,
    };
    let _u: i64 = 40;
    sink(x);
}

pub fn flow_guard_pass_mpsc() {
    let _a = p("fixture.rs:53:8 flow_guard_pass_mpsc");
    let ctx_s = source();
    let ctx_ch = std::sync::mpsc::channel::<i64>();
    let ctx_tx = ctx_ch.0;
    let ctx_rx = ctx_ch.1;
    let ctx_h = std::thread::spawn(move || {
        let _a = p("fixture.rs:59:36 closure");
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
    let _a = p("fixture.rs:71:8 ctx_scope_e");
    let g: i64 = if d() {
        30
    } else {
        -5
    };
    let x: i64 = match 5 {
        _ if g >= 0 => ctx_src,
        _ => 20,
    };
    let _u: i64 = 40;
    sink(x);
}

pub fn flow_guard_pass_scope() {
    let _a = p("fixture.rs:86:8 flow_guard_pass_scope");
    let ctx_s = source();
    std::thread::scope(|s| {
        let _a = p("fixture.rs:89:25 closure");
        let ctx_h = s.spawn(|| {
            let _a = p("fixture.rs:91:29 closure");
            ctx_scope_e(ctx_s);
        });
        let ctx_r = ctx_h.join();
        ctx_r.unwrap();
    });
}

pub fn ctx_thread_i(ctx_src: i64) {
    let _a = p("fixture.rs:100:8 ctx_thread_i");
    let g: i64 = if d() {
        ctx_src
    } else {
        -5
    };
    let x: i64 = match 5 {
        _ if g >= 0 => 10,
        _ => 20,
    };
    let _u: i64 = 40;
    sink(x);
}

pub fn flow_guard_cond_thread() {
    let _a = p("fixture.rs:115:8 flow_guard_cond_thread");
    let ctx_s = source();
    let ctx_h = std::thread::spawn(move || {
        let _a = p("fixture.rs:118:36 closure");
        ctx_thread_i(ctx_s);
    });
    let ctx_r = ctx_h.join();
    ctx_r.unwrap();
}

pub fn ctx_mpsc_i(ctx_src: i64) {
    let _a = p("fixture.rs:126:8 ctx_mpsc_i");
    let g: i64 = if d() {
        ctx_src
    } else {
        -5
    };
    let x: i64 = match 5 {
        _ if g >= 0 => 10,
        _ => 20,
    };
    let _u: i64 = 40;
    sink(x);
}

pub fn flow_guard_cond_mpsc() {
    let _a = p("fixture.rs:141:8 flow_guard_cond_mpsc");
    let ctx_s = source();
    let ctx_ch = std::sync::mpsc::channel::<i64>();
    let ctx_tx = ctx_ch.0;
    let ctx_rx = ctx_ch.1;
    let ctx_h = std::thread::spawn(move || {
        let _a = p("fixture.rs:147:36 closure");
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
    let _a = p("fixture.rs:159:8 ctx_scope_i");
    let g: i64 = if d() {
        ctx_src
    } else {
        -5
    };
    let x: i64 = match 5 {
        _ if g >= 0 => 10,
        _ => 20,
    };
    let _u: i64 = 40;
    sink(x);
}

pub fn flow_guard_cond_scope() {
    let _a = p("fixture.rs:174:8 flow_guard_cond_scope");
    let ctx_s = source();
    std::thread::scope(|s| {
        let _a = p("fixture.rs:177:25 closure");
        let ctx_h = s.spawn(|| {
            let _a = p("fixture.rs:179:29 closure");
            ctx_scope_i(ctx_s);
        });
        let ctx_r = ctx_h.join();
        ctx_r.unwrap();
    });
}

pub fn ctx_thread_c(ctx_src: i64) {
    let _a = p("fixture.rs:188:8 ctx_thread_c");
    let g: i64 = if d() {
        30
    } else {
        -5
    };
    let x: i64 = match 5 {
        _ if g >= 0 => 10,
        _ => 20,
    };
    let _u: i64 = ctx_src;
    sink(x);
}

pub fn ctrl_1_thread() {
    let _a = p("fixture.rs:203:8 ctrl_1_thread");
    let ctx_s = source();
    let ctx_h = std::thread::spawn(move || {
        let _a = p("fixture.rs:206:36 closure");
        ctx_thread_c(ctx_s);
    });
    let ctx_r = ctx_h.join();
    ctx_r.unwrap();
}

pub fn ctx_mpsc_c(ctx_src: i64) {
    let _a = p("fixture.rs:214:8 ctx_mpsc_c");
    let g: i64 = if d() {
        30
    } else {
        -5
    };
    let x: i64 = match 5 {
        _ if g >= 0 => 10,
        _ => 20,
    };
    let _u: i64 = ctx_src;
    sink(x);
}

pub fn ctrl_1_mpsc() {
    let _a = p("fixture.rs:229:8 ctrl_1_mpsc");
    let ctx_s = source();
    let ctx_ch = std::sync::mpsc::channel::<i64>();
    let ctx_tx = ctx_ch.0;
    let ctx_rx = ctx_ch.1;
    let ctx_h = std::thread::spawn(move || {
        let _a = p("fixture.rs:235:36 closure");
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
    let _a = p("fixture.rs:247:8 ctx_scope_c");
    let g: i64 = if d() {
        30
    } else {
        -5
    };
    let x: i64 = match 5 {
        _ if g >= 0 => 10,
        _ => 20,
    };
    let _u: i64 = ctx_src;
    sink(x);
}

pub fn ctrl_1_scope() {
    let _a = p("fixture.rs:262:8 ctrl_1_scope");
    let ctx_s = source();
    std::thread::scope(|s| {
        let _a = p("fixture.rs:265:25 closure");
        let ctx_h = s.spawn(|| {
            let _a = p("fixture.rs:267:29 closure");
            ctx_scope_c(ctx_s);
        });
        let ctx_r = ctx_h.join();
        ctx_r.unwrap();
    });
}

pub fn ctx_thread_se(ctx_src: String) {
    let _a = p("fixture.rs:276:8 ctx_thread_se");
    let g: i64 = if d() {
        30
    } else {
        -5
    };
    let x: String = match 5 {
        _ if g >= 0 => ctx_src,
        _ => "c20".to_string(),
    };
    let _u: String = "c40".to_string();
    sink_string(x);
}

pub fn flow_guard_pass_string_thread() {
    let _a = p("fixture.rs:291:8 flow_guard_pass_string_thread");
    let ctx_s = source_string();
    let ctx_h = std::thread::spawn(move || {
        let _a = p("fixture.rs:294:36 closure");
        ctx_thread_se(ctx_s);
    });
    let ctx_r = ctx_h.join();
    ctx_r.unwrap();
}

pub fn ctx_mpsc_se(ctx_src: String) {
    let _a = p("fixture.rs:302:8 ctx_mpsc_se");
    let g: i64 = if d() {
        30
    } else {
        -5
    };
    let x: String = match 5 {
        _ if g >= 0 => ctx_src,
        _ => "c20".to_string(),
    };
    let _u: String = "c40".to_string();
    sink_string(x);
}

pub fn flow_guard_pass_string_mpsc() {
    let _a = p("fixture.rs:317:8 flow_guard_pass_string_mpsc");
    let ctx_s = source_string();
    let ctx_ch = std::sync::mpsc::channel::<String>();
    let ctx_tx = ctx_ch.0;
    let ctx_rx = ctx_ch.1;
    let ctx_h = std::thread::spawn(move || {
        let _a = p("fixture.rs:323:36 closure");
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
    let _a = p("fixture.rs:335:8 ctx_scope_se");
    let g: i64 = if d() {
        30
    } else {
        -5
    };
    let x: String = match 5 {
        _ if g >= 0 => ctx_src,
        _ => "c20".to_string(),
    };
    let _u: String = "c40".to_string();
    sink_string(x);
}

pub fn flow_guard_pass_string_scope() {
    let _a = p("fixture.rs:350:8 flow_guard_pass_string_scope");
    let ctx_s = source_string();
    std::thread::scope(|s| {
        let _a = p("fixture.rs:353:25 closure");
        let ctx_h = s.spawn(|| {
            let _a = p("fixture.rs:355:29 closure");
            ctx_scope_se(ctx_s);
        });
        let ctx_r = ctx_h.join();
        ctx_r.unwrap();
    });
}

pub fn ctx_thread_sc(ctx_src: String) {
    let _a = p("fixture.rs:364:8 ctx_thread_sc");
    let g: i64 = if d() {
        30
    } else {
        -5
    };
    let x: String = match 5 {
        _ if g >= 0 => "c10".to_string(),
        _ => "c20".to_string(),
    };
    let _u: String = ctx_src;
    sink_string(x);
}

pub fn ctrl_2_thread() {
    let _a = p("fixture.rs:379:8 ctrl_2_thread");
    let ctx_s = source_string();
    let ctx_h = std::thread::spawn(move || {
        let _a = p("fixture.rs:382:36 closure");
        ctx_thread_sc(ctx_s);
    });
    let ctx_r = ctx_h.join();
    ctx_r.unwrap();
}

pub fn ctx_mpsc_sc(ctx_src: String) {
    let _a = p("fixture.rs:390:8 ctx_mpsc_sc");
    let g: i64 = if d() {
        30
    } else {
        -5
    };
    let x: String = match 5 {
        _ if g >= 0 => "c10".to_string(),
        _ => "c20".to_string(),
    };
    let _u: String = ctx_src;
    sink_string(x);
}

pub fn ctrl_2_mpsc() {
    let _a = p("fixture.rs:405:8 ctrl_2_mpsc");
    let ctx_s = source_string();
    let ctx_ch = std::sync::mpsc::channel::<String>();
    let ctx_tx = ctx_ch.0;
    let ctx_rx = ctx_ch.1;
    let ctx_h = std::thread::spawn(move || {
        let _a = p("fixture.rs:411:36 closure");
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
    let _a = p("fixture.rs:423:8 ctx_scope_sc");
    let g: i64 = if d() {
        30
    } else {
        -5
    };
    let x: String = match 5 {
        _ if g >= 0 => "c10".to_string(),
        _ => "c20".to_string(),
    };
    let _u: String = ctx_src;
    sink_string(x);
}

pub fn ctrl_2_scope() {
    let _a = p("fixture.rs:438:8 ctrl_2_scope");
    let ctx_s = source_string();
    std::thread::scope(|s| {
        let _a = p("fixture.rs:441:25 closure");
        let ctx_h = s.spawn(|| {
            let _a = p("fixture.rs:443:29 closure");
            ctx_scope_sc(ctx_s);
        });
        let ctx_r = ctx_h.join();
        ctx_r.unwrap();
    });
}
