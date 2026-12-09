use crate::rt::{p, t};

pub fn fixture() {
    let _a = p("fixture.rs:3:8 fixture");
    t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{sink, sink_string, source, source_string};

pub fn ctx_thread_e(ctx_src: i64) {
    let _a = p("fixture.rs:12:8 ctx_thread_e");
    let n: i64 = cfg_select! {
        false => 10,
        true => ctx_src,
        _ => 0,
    };
    sink(n);
}

pub fn flow_selected_arm_thread() {
    let _a = p("fixture.rs:22:8 flow_selected_arm_thread");
    let ctx_s = source();
    let ctx_h = std::thread::spawn(move || {
        let _a = p("fixture.rs:25:36 closure");
        ctx_thread_e(ctx_s);
    });
    let ctx_r = ctx_h.join();
    ctx_r.unwrap();
}

pub fn ctx_mpsc_e(ctx_src: i64) {
    let _a = p("fixture.rs:33:8 ctx_mpsc_e");
    let n: i64 = cfg_select! {
        false => 10,
        true => ctx_src,
        _ => 0,
    };
    sink(n);
}

pub fn flow_selected_arm_mpsc() {
    let _a = p("fixture.rs:43:8 flow_selected_arm_mpsc");
    let ctx_s = source();
    let ctx_ch = std::sync::mpsc::channel::<i64>();
    let ctx_tx = ctx_ch.0;
    let ctx_rx = ctx_ch.1;
    let ctx_h = std::thread::spawn(move || {
        let _a = p("fixture.rs:49:36 closure");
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
    let _a = p("fixture.rs:61:8 ctx_scope_e");
    let n: i64 = cfg_select! {
        false => 10,
        true => ctx_src,
        _ => 0,
    };
    sink(n);
}

pub fn flow_selected_arm_scope() {
    let _a = p("fixture.rs:71:8 flow_selected_arm_scope");
    let ctx_s = source();
    std::thread::scope(|s| {
        let _a = p("fixture.rs:74:25 closure");
        let ctx_h = s.spawn(|| {
            let _a = p("fixture.rs:76:29 closure");
            ctx_scope_e(ctx_s);
        });
        let ctx_r = ctx_h.join();
        ctx_r.unwrap();
    });
}

pub fn ctx_thread_c(ctx_src: i64) {
    let _a = p("fixture.rs:85:8 ctx_thread_c");
    let n: i64 = cfg_select! {
        false => ctx_src,
        true => 20,
        _ => 0,
    };
    sink(n);
}

pub fn ctrl_1_thread() {
    let _a = p("fixture.rs:95:8 ctrl_1_thread");
    let ctx_s = source();
    let ctx_h = std::thread::spawn(move || {
        let _a = p("fixture.rs:98:36 closure");
        ctx_thread_c(ctx_s);
    });
    let ctx_r = ctx_h.join();
    ctx_r.unwrap();
}

pub fn ctx_mpsc_c(ctx_src: i64) {
    let _a = p("fixture.rs:106:8 ctx_mpsc_c");
    let n: i64 = cfg_select! {
        false => ctx_src,
        true => 20,
        _ => 0,
    };
    sink(n);
}

pub fn ctrl_1_mpsc() {
    let _a = p("fixture.rs:116:8 ctrl_1_mpsc");
    let ctx_s = source();
    let ctx_ch = std::sync::mpsc::channel::<i64>();
    let ctx_tx = ctx_ch.0;
    let ctx_rx = ctx_ch.1;
    let ctx_h = std::thread::spawn(move || {
        let _a = p("fixture.rs:122:36 closure");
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
    let _a = p("fixture.rs:134:8 ctx_scope_c");
    let n: i64 = cfg_select! {
        false => ctx_src,
        true => 20,
        _ => 0,
    };
    sink(n);
}

pub fn ctrl_1_scope() {
    let _a = p("fixture.rs:144:8 ctrl_1_scope");
    let ctx_s = source();
    std::thread::scope(|s| {
        let _a = p("fixture.rs:147:25 closure");
        let ctx_h = s.spawn(|| {
            let _a = p("fixture.rs:149:29 closure");
            ctx_scope_c(ctx_s);
        });
        let ctx_r = ctx_h.join();
        ctx_r.unwrap();
    });
}

pub fn ctx_thread_se(ctx_src: String) {
    let _a = p("fixture.rs:158:8 ctx_thread_se");
    let n: String = cfg_select! {
        false => "c10".to_string(),
        true => ctx_src,
        _ => String::new(),
    };
    sink_string(n);
}

pub fn flow_selected_arm_string_thread() {
    let _a = p("fixture.rs:168:8 flow_selected_arm_string_thread");
    let ctx_s = source_string();
    let ctx_h = std::thread::spawn(move || {
        let _a = p("fixture.rs:171:36 closure");
        ctx_thread_se(ctx_s);
    });
    let ctx_r = ctx_h.join();
    ctx_r.unwrap();
}

pub fn ctx_mpsc_se(ctx_src: String) {
    let _a = p("fixture.rs:179:8 ctx_mpsc_se");
    let n: String = cfg_select! {
        false => "c10".to_string(),
        true => ctx_src,
        _ => String::new(),
    };
    sink_string(n);
}

pub fn flow_selected_arm_string_mpsc() {
    let _a = p("fixture.rs:189:8 flow_selected_arm_string_mpsc");
    let ctx_s = source_string();
    let ctx_ch = std::sync::mpsc::channel::<String>();
    let ctx_tx = ctx_ch.0;
    let ctx_rx = ctx_ch.1;
    let ctx_h = std::thread::spawn(move || {
        let _a = p("fixture.rs:195:36 closure");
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
    let _a = p("fixture.rs:207:8 ctx_scope_se");
    let n: String = cfg_select! {
        false => "c10".to_string(),
        true => ctx_src,
        _ => String::new(),
    };
    sink_string(n);
}

pub fn flow_selected_arm_string_scope() {
    let _a = p("fixture.rs:217:8 flow_selected_arm_string_scope");
    let ctx_s = source_string();
    std::thread::scope(|s| {
        let _a = p("fixture.rs:220:25 closure");
        let ctx_h = s.spawn(|| {
            let _a = p("fixture.rs:222:29 closure");
            ctx_scope_se(ctx_s);
        });
        let ctx_r = ctx_h.join();
        ctx_r.unwrap();
    });
}

pub fn ctx_thread_sc(ctx_src: String) {
    let _a = p("fixture.rs:231:8 ctx_thread_sc");
    let n: String = cfg_select! {
        false => ctx_src,
        true => "c20".to_string(),
        _ => String::new(),
    };
    sink_string(n);
}

pub fn ctrl_2_thread() {
    let _a = p("fixture.rs:241:8 ctrl_2_thread");
    let ctx_s = source_string();
    let ctx_h = std::thread::spawn(move || {
        let _a = p("fixture.rs:244:36 closure");
        ctx_thread_sc(ctx_s);
    });
    let ctx_r = ctx_h.join();
    ctx_r.unwrap();
}

pub fn ctx_mpsc_sc(ctx_src: String) {
    let _a = p("fixture.rs:252:8 ctx_mpsc_sc");
    let n: String = cfg_select! {
        false => ctx_src,
        true => "c20".to_string(),
        _ => String::new(),
    };
    sink_string(n);
}

pub fn ctrl_2_mpsc() {
    let _a = p("fixture.rs:262:8 ctrl_2_mpsc");
    let ctx_s = source_string();
    let ctx_ch = std::sync::mpsc::channel::<String>();
    let ctx_tx = ctx_ch.0;
    let ctx_rx = ctx_ch.1;
    let ctx_h = std::thread::spawn(move || {
        let _a = p("fixture.rs:268:36 closure");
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
    let _a = p("fixture.rs:280:8 ctx_scope_sc");
    let n: String = cfg_select! {
        false => ctx_src,
        true => "c20".to_string(),
        _ => String::new(),
    };
    sink_string(n);
}

pub fn ctrl_2_scope() {
    let _a = p("fixture.rs:290:8 ctrl_2_scope");
    let ctx_s = source_string();
    std::thread::scope(|s| {
        let _a = p("fixture.rs:293:25 closure");
        let ctx_h = s.spawn(|| {
            let _a = p("fixture.rs:295:29 closure");
            ctx_scope_sc(ctx_s);
        });
        let ctx_r = ctx_h.join();
        ctx_r.unwrap();
    });
}
