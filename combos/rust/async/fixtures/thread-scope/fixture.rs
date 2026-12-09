use crate::rt::{p, t};

pub fn fixture() {
    let _a = p("fixture.rs:3:8 fixture");
    t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{sink, sink_string, source, source_string};

pub fn ctx_thread_e(ctx_src: i64) {
    let _a = p("fixture.rs:12:8 ctx_thread_e");
    let x: i64 = ctx_src;
    let y: i64 = 20;
    let mut out: i64 = 0;
    std::thread::scope(|s| {
        let _a = p("fixture.rs:17:25 closure");
        let h = s.spawn(move || {
            let _a = p("fixture.rs:19:25 inner");
            x.clone()
        });
        let r = h.join();
        out = r.unwrap();
    });
    sink(out);
}

pub fn flow_scope_join_thread() {
    let _a = p("fixture.rs:29:8 flow_scope_join_thread");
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
    let x: i64 = ctx_src;
    let y: i64 = 20;
    let mut out: i64 = 0;
    std::thread::scope(|s| {
        let _a = p("fixture.rs:45:25 closure");
        let h = s.spawn(move || {
            let _a = p("fixture.rs:47:25 inner");
            x.clone()
        });
        let r = h.join();
        out = r.unwrap();
    });
    sink(out);
}

pub fn flow_scope_join_mpsc() {
    let _a = p("fixture.rs:57:8 flow_scope_join_mpsc");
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
    let x: i64 = ctx_src;
    let y: i64 = 20;
    let mut out: i64 = 0;
    std::thread::scope(|s| {
        let _a = p("fixture.rs:80:25 closure");
        let h = s.spawn(move || {
            let _a = p("fixture.rs:82:25 inner");
            x.clone()
        });
        let r = h.join();
        out = r.unwrap();
    });
    sink(out);
}

pub fn flow_scope_join_scope() {
    let _a = p("fixture.rs:92:8 flow_scope_join_scope");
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

pub fn ctx_thread_c(ctx_src: i64) {
    let _a = p("fixture.rs:106:8 ctx_thread_c");
    let x: i64 = 10;
    let y: i64 = ctx_src;
    let mut out: i64 = 0;
    std::thread::scope(|s| {
        let _a = p("fixture.rs:111:25 closure");
        let h = s.spawn(move || {
            let _a = p("fixture.rs:113:25 inner");
            x.clone()
        });
        let r = h.join();
        out = r.unwrap();
    });
    sink(out);
}

pub fn ctrl_1_thread() {
    let _a = p("fixture.rs:123:8 ctrl_1_thread");
    let ctx_s = source();
    let ctx_h = std::thread::spawn(move || {
        let _a = p("fixture.rs:126:36 closure");
        ctx_thread_c(ctx_s);
    });
    let ctx_r = ctx_h.join();
    ctx_r.unwrap();
}

pub fn ctx_mpsc_c(ctx_src: i64) {
    let _a = p("fixture.rs:134:8 ctx_mpsc_c");
    let x: i64 = 10;
    let y: i64 = ctx_src;
    let mut out: i64 = 0;
    std::thread::scope(|s| {
        let _a = p("fixture.rs:139:25 closure");
        let h = s.spawn(move || {
            let _a = p("fixture.rs:141:25 inner");
            x.clone()
        });
        let r = h.join();
        out = r.unwrap();
    });
    sink(out);
}

pub fn ctrl_1_mpsc() {
    let _a = p("fixture.rs:151:8 ctrl_1_mpsc");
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
    ctx_mpsc_c(ctx_v);
}

pub fn ctx_scope_c(ctx_src: i64) {
    let _a = p("fixture.rs:169:8 ctx_scope_c");
    let x: i64 = 10;
    let y: i64 = ctx_src;
    let mut out: i64 = 0;
    std::thread::scope(|s| {
        let _a = p("fixture.rs:174:25 closure");
        let h = s.spawn(move || {
            let _a = p("fixture.rs:176:25 inner");
            x.clone()
        });
        let r = h.join();
        out = r.unwrap();
    });
    sink(out);
}

pub fn ctrl_1_scope() {
    let _a = p("fixture.rs:186:8 ctrl_1_scope");
    let ctx_s = source();
    std::thread::scope(|s| {
        let _a = p("fixture.rs:189:25 closure");
        let ctx_h = s.spawn(|| {
            let _a = p("fixture.rs:191:29 closure");
            ctx_scope_c(ctx_s);
        });
        let ctx_r = ctx_h.join();
        ctx_r.unwrap();
    });
}

pub fn ctx_thread_se(ctx_src: String) {
    let _a = p("fixture.rs:200:8 ctx_thread_se");
    let x: String = ctx_src;
    let y: String = "c20".to_string();
    let mut out: String = String::new();
    std::thread::scope(|s| {
        let _a = p("fixture.rs:205:25 closure");
        let h = s.spawn(move || {
            let _a = p("fixture.rs:207:25 inner");
            x.clone()
        });
        let r = h.join();
        out = r.unwrap();
    });
    sink_string(out);
}

pub fn flow_scope_join_string_thread() {
    let _a = p("fixture.rs:217:8 flow_scope_join_string_thread");
    let ctx_s = source_string();
    let ctx_h = std::thread::spawn(move || {
        let _a = p("fixture.rs:220:36 closure");
        ctx_thread_se(ctx_s);
    });
    let ctx_r = ctx_h.join();
    ctx_r.unwrap();
}

pub fn ctx_mpsc_se(ctx_src: String) {
    let _a = p("fixture.rs:228:8 ctx_mpsc_se");
    let x: String = ctx_src;
    let y: String = "c20".to_string();
    let mut out: String = String::new();
    std::thread::scope(|s| {
        let _a = p("fixture.rs:233:25 closure");
        let h = s.spawn(move || {
            let _a = p("fixture.rs:235:25 inner");
            x.clone()
        });
        let r = h.join();
        out = r.unwrap();
    });
    sink_string(out);
}

pub fn flow_scope_join_string_mpsc() {
    let _a = p("fixture.rs:245:8 flow_scope_join_string_mpsc");
    let ctx_s = source_string();
    let ctx_ch = std::sync::mpsc::channel::<String>();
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
    ctx_mpsc_se(ctx_v);
}

pub fn ctx_scope_se(ctx_src: String) {
    let _a = p("fixture.rs:263:8 ctx_scope_se");
    let x: String = ctx_src;
    let y: String = "c20".to_string();
    let mut out: String = String::new();
    std::thread::scope(|s| {
        let _a = p("fixture.rs:268:25 closure");
        let h = s.spawn(move || {
            let _a = p("fixture.rs:270:25 inner");
            x.clone()
        });
        let r = h.join();
        out = r.unwrap();
    });
    sink_string(out);
}

pub fn flow_scope_join_string_scope() {
    let _a = p("fixture.rs:280:8 flow_scope_join_string_scope");
    let ctx_s = source_string();
    std::thread::scope(|s| {
        let _a = p("fixture.rs:283:25 closure");
        let ctx_h = s.spawn(|| {
            let _a = p("fixture.rs:285:29 closure");
            ctx_scope_se(ctx_s);
        });
        let ctx_r = ctx_h.join();
        ctx_r.unwrap();
    });
}

pub fn ctx_thread_sc(ctx_src: String) {
    let _a = p("fixture.rs:294:8 ctx_thread_sc");
    let x: String = "c10".to_string();
    let y: String = ctx_src;
    let mut out: String = String::new();
    std::thread::scope(|s| {
        let _a = p("fixture.rs:299:25 closure");
        let h = s.spawn(move || {
            let _a = p("fixture.rs:301:25 inner");
            x.clone()
        });
        let r = h.join();
        out = r.unwrap();
    });
    sink_string(out);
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
    let x: String = "c10".to_string();
    let y: String = ctx_src;
    let mut out: String = String::new();
    std::thread::scope(|s| {
        let _a = p("fixture.rs:327:25 closure");
        let h = s.spawn(move || {
            let _a = p("fixture.rs:329:25 inner");
            x.clone()
        });
        let r = h.join();
        out = r.unwrap();
    });
    sink_string(out);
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
    let x: String = "c10".to_string();
    let y: String = ctx_src;
    let mut out: String = String::new();
    std::thread::scope(|s| {
        let _a = p("fixture.rs:362:25 closure");
        let h = s.spawn(move || {
            let _a = p("fixture.rs:364:25 inner");
            x.clone()
        });
        let r = h.join();
        out = r.unwrap();
    });
    sink_string(out);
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
