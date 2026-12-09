use crate::rt::{p, t};

pub fn fixture() {
    let _a = p("fixture.rs:3:8 fixture");
    t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{d, sink, sink_string, source, source_string};

pub fn ctx_thread_e(ctx_src: i64) {
    let _a = p("fixture.rs:12:8 ctx_thread_e");
    let x: i64 = if d() || 30 < 0 {
        ctx_src
    } else {
        20
    };
    let _u: i64 = 40;
    sink(x);
}

pub fn flow_if_then_thread() {
    let _a = p("fixture.rs:23:8 flow_if_then_thread");
    let ctx_s = source();
    let ctx_h = std::thread::spawn(move || {
        let _a = p("fixture.rs:26:36 closure");
        ctx_thread_e(ctx_s);
    });
    let ctx_r = ctx_h.join();
    ctx_r.unwrap();
}

pub fn ctx_mpsc_e(ctx_src: i64) {
    let _a = p("fixture.rs:34:8 ctx_mpsc_e");
    let x: i64 = if d() || 30 < 0 {
        ctx_src
    } else {
        20
    };
    let _u: i64 = 40;
    sink(x);
}

pub fn flow_if_then_mpsc() {
    let _a = p("fixture.rs:45:8 flow_if_then_mpsc");
    let ctx_s = source();
    let ctx_ch = std::sync::mpsc::channel::<i64>();
    let ctx_tx = ctx_ch.0;
    let ctx_rx = ctx_ch.1;
    let ctx_h = std::thread::spawn(move || {
        let _a = p("fixture.rs:51:36 closure");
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
    let _a = p("fixture.rs:63:8 ctx_scope_e");
    let x: i64 = if d() || 30 < 0 {
        ctx_src
    } else {
        20
    };
    let _u: i64 = 40;
    sink(x);
}

pub fn flow_if_then_scope() {
    let _a = p("fixture.rs:74:8 flow_if_then_scope");
    let ctx_s = source();
    std::thread::scope(|s| {
        let _a = p("fixture.rs:77:25 closure");
        let ctx_h = s.spawn(|| {
            let _a = p("fixture.rs:79:29 closure");
            ctx_scope_e(ctx_s);
        });
        let ctx_r = ctx_h.join();
        ctx_r.unwrap();
    });
}

pub fn ctx_thread_i(ctx_src: i64) {
    let _a = p("fixture.rs:88:8 ctx_thread_i");
    let x: i64 = if d() || ctx_src < 0 {
        10
    } else {
        20
    };
    let _u: i64 = 40;
    sink(x);
}

pub fn flow_if_cond_thread() {
    let _a = p("fixture.rs:99:8 flow_if_cond_thread");
    let ctx_s = source();
    let ctx_h = std::thread::spawn(move || {
        let _a = p("fixture.rs:102:36 closure");
        ctx_thread_i(ctx_s);
    });
    let ctx_r = ctx_h.join();
    ctx_r.unwrap();
}

pub fn ctx_mpsc_i(ctx_src: i64) {
    let _a = p("fixture.rs:110:8 ctx_mpsc_i");
    let x: i64 = if d() || ctx_src < 0 {
        10
    } else {
        20
    };
    let _u: i64 = 40;
    sink(x);
}

pub fn flow_if_cond_mpsc() {
    let _a = p("fixture.rs:121:8 flow_if_cond_mpsc");
    let ctx_s = source();
    let ctx_ch = std::sync::mpsc::channel::<i64>();
    let ctx_tx = ctx_ch.0;
    let ctx_rx = ctx_ch.1;
    let ctx_h = std::thread::spawn(move || {
        let _a = p("fixture.rs:127:36 closure");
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
    let _a = p("fixture.rs:139:8 ctx_scope_i");
    let x: i64 = if d() || ctx_src < 0 {
        10
    } else {
        20
    };
    let _u: i64 = 40;
    sink(x);
}

pub fn flow_if_cond_scope() {
    let _a = p("fixture.rs:150:8 flow_if_cond_scope");
    let ctx_s = source();
    std::thread::scope(|s| {
        let _a = p("fixture.rs:153:25 closure");
        let ctx_h = s.spawn(|| {
            let _a = p("fixture.rs:155:29 closure");
            ctx_scope_i(ctx_s);
        });
        let ctx_r = ctx_h.join();
        ctx_r.unwrap();
    });
}

pub fn ctx_thread_c(ctx_src: i64) {
    let _a = p("fixture.rs:164:8 ctx_thread_c");
    let x: i64 = if d() || 30 < 0 {
        10
    } else {
        20
    };
    let _u: i64 = ctx_src;
    sink(x);
}

pub fn ctrl_1_thread() {
    let _a = p("fixture.rs:175:8 ctrl_1_thread");
    let ctx_s = source();
    let ctx_h = std::thread::spawn(move || {
        let _a = p("fixture.rs:178:36 closure");
        ctx_thread_c(ctx_s);
    });
    let ctx_r = ctx_h.join();
    ctx_r.unwrap();
}

pub fn ctx_mpsc_c(ctx_src: i64) {
    let _a = p("fixture.rs:186:8 ctx_mpsc_c");
    let x: i64 = if d() || 30 < 0 {
        10
    } else {
        20
    };
    let _u: i64 = ctx_src;
    sink(x);
}

pub fn ctrl_1_mpsc() {
    let _a = p("fixture.rs:197:8 ctrl_1_mpsc");
    let ctx_s = source();
    let ctx_ch = std::sync::mpsc::channel::<i64>();
    let ctx_tx = ctx_ch.0;
    let ctx_rx = ctx_ch.1;
    let ctx_h = std::thread::spawn(move || {
        let _a = p("fixture.rs:203:36 closure");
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
    let _a = p("fixture.rs:215:8 ctx_scope_c");
    let x: i64 = if d() || 30 < 0 {
        10
    } else {
        20
    };
    let _u: i64 = ctx_src;
    sink(x);
}

pub fn ctrl_1_scope() {
    let _a = p("fixture.rs:226:8 ctrl_1_scope");
    let ctx_s = source();
    std::thread::scope(|s| {
        let _a = p("fixture.rs:229:25 closure");
        let ctx_h = s.spawn(|| {
            let _a = p("fixture.rs:231:29 closure");
            ctx_scope_c(ctx_s);
        });
        let ctx_r = ctx_h.join();
        ctx_r.unwrap();
    });
}

pub fn ctx_thread_se(ctx_src: String) {
    let _a = p("fixture.rs:240:8 ctx_thread_se");
    let x: String = if d() || 30 < 0 {
        ctx_src
    } else {
        "c20".to_string()
    };
    let _u: String = "c40".to_string();
    sink_string(x);
}

pub fn flow_if_then_string_thread() {
    let _a = p("fixture.rs:251:8 flow_if_then_string_thread");
    let ctx_s = source_string();
    let ctx_h = std::thread::spawn(move || {
        let _a = p("fixture.rs:254:36 closure");
        ctx_thread_se(ctx_s);
    });
    let ctx_r = ctx_h.join();
    ctx_r.unwrap();
}

pub fn ctx_mpsc_se(ctx_src: String) {
    let _a = p("fixture.rs:262:8 ctx_mpsc_se");
    let x: String = if d() || 30 < 0 {
        ctx_src
    } else {
        "c20".to_string()
    };
    let _u: String = "c40".to_string();
    sink_string(x);
}

pub fn flow_if_then_string_mpsc() {
    let _a = p("fixture.rs:273:8 flow_if_then_string_mpsc");
    let ctx_s = source_string();
    let ctx_ch = std::sync::mpsc::channel::<String>();
    let ctx_tx = ctx_ch.0;
    let ctx_rx = ctx_ch.1;
    let ctx_h = std::thread::spawn(move || {
        let _a = p("fixture.rs:279:36 closure");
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
    let _a = p("fixture.rs:291:8 ctx_scope_se");
    let x: String = if d() || 30 < 0 {
        ctx_src
    } else {
        "c20".to_string()
    };
    let _u: String = "c40".to_string();
    sink_string(x);
}

pub fn flow_if_then_string_scope() {
    let _a = p("fixture.rs:302:8 flow_if_then_string_scope");
    let ctx_s = source_string();
    std::thread::scope(|s| {
        let _a = p("fixture.rs:305:25 closure");
        let ctx_h = s.spawn(|| {
            let _a = p("fixture.rs:307:29 closure");
            ctx_scope_se(ctx_s);
        });
        let ctx_r = ctx_h.join();
        ctx_r.unwrap();
    });
}

pub fn ctx_thread_sc(ctx_src: String) {
    let _a = p("fixture.rs:316:8 ctx_thread_sc");
    let x: String = if d() || 30 < 0 {
        "c10".to_string()
    } else {
        "c20".to_string()
    };
    let _u: String = ctx_src;
    sink_string(x);
}

pub fn ctrl_2_thread() {
    let _a = p("fixture.rs:327:8 ctrl_2_thread");
    let ctx_s = source_string();
    let ctx_h = std::thread::spawn(move || {
        let _a = p("fixture.rs:330:36 closure");
        ctx_thread_sc(ctx_s);
    });
    let ctx_r = ctx_h.join();
    ctx_r.unwrap();
}

pub fn ctx_mpsc_sc(ctx_src: String) {
    let _a = p("fixture.rs:338:8 ctx_mpsc_sc");
    let x: String = if d() || 30 < 0 {
        "c10".to_string()
    } else {
        "c20".to_string()
    };
    let _u: String = ctx_src;
    sink_string(x);
}

pub fn ctrl_2_mpsc() {
    let _a = p("fixture.rs:349:8 ctrl_2_mpsc");
    let ctx_s = source_string();
    let ctx_ch = std::sync::mpsc::channel::<String>();
    let ctx_tx = ctx_ch.0;
    let ctx_rx = ctx_ch.1;
    let ctx_h = std::thread::spawn(move || {
        let _a = p("fixture.rs:355:36 closure");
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
    let _a = p("fixture.rs:367:8 ctx_scope_sc");
    let x: String = if d() || 30 < 0 {
        "c10".to_string()
    } else {
        "c20".to_string()
    };
    let _u: String = ctx_src;
    sink_string(x);
}

pub fn ctrl_2_scope() {
    let _a = p("fixture.rs:378:8 ctrl_2_scope");
    let ctx_s = source_string();
    std::thread::scope(|s| {
        let _a = p("fixture.rs:381:25 closure");
        let ctx_h = s.spawn(|| {
            let _a = p("fixture.rs:383:29 closure");
            ctx_scope_sc(ctx_s);
        });
        let ctx_r = ctx_h.join();
        ctx_r.unwrap();
    });
}
