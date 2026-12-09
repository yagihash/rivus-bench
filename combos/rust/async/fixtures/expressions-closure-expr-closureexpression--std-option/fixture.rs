use crate::rt::{p, t};

pub fn fixture() {
    let _a = p("fixture.rs:3:8 fixture");
    t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{d, sink, sink_string, source, source_string};

pub fn ctx_thread_e(ctx_src: i64) {
    let _a = p("fixture.rs:12:8 ctx_thread_e");
    let a: i64 = ctx_src;
    let u: i64 = 30;
    let o = if crate::rt::d() {
        Some(a)
    } else {
        None
    };
    let m = o.map(|x| {
        let _a = p("fixture.rs:21:19 closure");
        x
    });
    let r = m.unwrap_or_else(|| {
        let _a = p("fixture.rs:25:30 closure");
        20
    });
    sink(r);
}

pub fn flow_map_arg_thread() {
    let _a = p("fixture.rs:32:8 flow_map_arg_thread");
    let ctx_s = source();
    let ctx_h = std::thread::spawn(move || {
        let _a = p("fixture.rs:35:36 closure");
        ctx_thread_e(ctx_s);
    });
    let ctx_r = ctx_h.join();
    ctx_r.unwrap();
}

pub fn ctx_mpsc_e(ctx_src: i64) {
    let _a = p("fixture.rs:43:8 ctx_mpsc_e");
    let a: i64 = ctx_src;
    let u: i64 = 30;
    let o = if crate::rt::d() {
        Some(a)
    } else {
        None
    };
    let m = o.map(|x| {
        let _a = p("fixture.rs:52:19 closure");
        x
    });
    let r = m.unwrap_or_else(|| {
        let _a = p("fixture.rs:56:30 closure");
        20
    });
    sink(r);
}

pub fn flow_map_arg_mpsc() {
    let _a = p("fixture.rs:63:8 flow_map_arg_mpsc");
    let ctx_s = source();
    let ctx_ch = std::sync::mpsc::channel::<i64>();
    let ctx_tx = ctx_ch.0;
    let ctx_rx = ctx_ch.1;
    let ctx_h = std::thread::spawn(move || {
        let _a = p("fixture.rs:69:36 closure");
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
    let _a = p("fixture.rs:81:8 ctx_scope_e");
    let a: i64 = ctx_src;
    let u: i64 = 30;
    let o = if crate::rt::d() {
        Some(a)
    } else {
        None
    };
    let m = o.map(|x| {
        let _a = p("fixture.rs:90:19 closure");
        x
    });
    let r = m.unwrap_or_else(|| {
        let _a = p("fixture.rs:94:30 closure");
        20
    });
    sink(r);
}

pub fn flow_map_arg_scope() {
    let _a = p("fixture.rs:101:8 flow_map_arg_scope");
    let ctx_s = source();
    std::thread::scope(|s| {
        let _a = p("fixture.rs:104:25 closure");
        let ctx_h = s.spawn(|| {
            let _a = p("fixture.rs:106:29 closure");
            ctx_scope_e(ctx_s);
        });
        let ctx_r = ctx_h.join();
        ctx_r.unwrap();
    });
}

pub fn ctx_thread_c(ctx_src: i64) {
    let _a = p("fixture.rs:115:8 ctx_thread_c");
    let a: i64 = 10;
    let u: i64 = ctx_src;
    let o = if crate::rt::d() {
        Some(a)
    } else {
        None
    };
    let m = o.map(|x| {
        let _a = p("fixture.rs:124:19 closure");
        x
    });
    let r = m.unwrap_or_else(|| {
        let _a = p("fixture.rs:128:30 closure");
        20
    });
    sink(r);
}

pub fn ctrl_1_thread() {
    let _a = p("fixture.rs:135:8 ctrl_1_thread");
    let ctx_s = source();
    let ctx_h = std::thread::spawn(move || {
        let _a = p("fixture.rs:138:36 closure");
        ctx_thread_c(ctx_s);
    });
    let ctx_r = ctx_h.join();
    ctx_r.unwrap();
}

pub fn ctx_mpsc_c(ctx_src: i64) {
    let _a = p("fixture.rs:146:8 ctx_mpsc_c");
    let a: i64 = 10;
    let u: i64 = ctx_src;
    let o = if crate::rt::d() {
        Some(a)
    } else {
        None
    };
    let m = o.map(|x| {
        let _a = p("fixture.rs:155:19 closure");
        x
    });
    let r = m.unwrap_or_else(|| {
        let _a = p("fixture.rs:159:30 closure");
        20
    });
    sink(r);
}

pub fn ctrl_1_mpsc() {
    let _a = p("fixture.rs:166:8 ctrl_1_mpsc");
    let ctx_s = source();
    let ctx_ch = std::sync::mpsc::channel::<i64>();
    let ctx_tx = ctx_ch.0;
    let ctx_rx = ctx_ch.1;
    let ctx_h = std::thread::spawn(move || {
        let _a = p("fixture.rs:172:36 closure");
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
    let _a = p("fixture.rs:184:8 ctx_scope_c");
    let a: i64 = 10;
    let u: i64 = ctx_src;
    let o = if crate::rt::d() {
        Some(a)
    } else {
        None
    };
    let m = o.map(|x| {
        let _a = p("fixture.rs:193:19 closure");
        x
    });
    let r = m.unwrap_or_else(|| {
        let _a = p("fixture.rs:197:30 closure");
        20
    });
    sink(r);
}

pub fn ctrl_1_scope() {
    let _a = p("fixture.rs:204:8 ctrl_1_scope");
    let ctx_s = source();
    std::thread::scope(|s| {
        let _a = p("fixture.rs:207:25 closure");
        let ctx_h = s.spawn(|| {
            let _a = p("fixture.rs:209:29 closure");
            ctx_scope_c(ctx_s);
        });
        let ctx_r = ctx_h.join();
        ctx_r.unwrap();
    });
}

pub fn ctx_thread_se(ctx_src: String) {
    let _a = p("fixture.rs:218:8 ctx_thread_se");
    let a: String = ctx_src;
    let u: String = "c30".to_string();
    let o = if crate::rt::d() {
        Some(a)
    } else {
        None
    };
    let m = o.map(|x| {
        let _a = p("fixture.rs:227:19 closure");
        x
    });
    let r = m.unwrap_or_else(|| {
        let _a = p("fixture.rs:231:30 closure");
        "c20".to_string()
    });
    sink_string(r);
}

pub fn flow_map_arg_string_thread() {
    let _a = p("fixture.rs:238:8 flow_map_arg_string_thread");
    let ctx_s = source_string();
    let ctx_h = std::thread::spawn(move || {
        let _a = p("fixture.rs:241:36 closure");
        ctx_thread_se(ctx_s);
    });
    let ctx_r = ctx_h.join();
    ctx_r.unwrap();
}

pub fn ctx_mpsc_se(ctx_src: String) {
    let _a = p("fixture.rs:249:8 ctx_mpsc_se");
    let a: String = ctx_src;
    let u: String = "c30".to_string();
    let o = if crate::rt::d() {
        Some(a)
    } else {
        None
    };
    let m = o.map(|x| {
        let _a = p("fixture.rs:258:19 closure");
        x
    });
    let r = m.unwrap_or_else(|| {
        let _a = p("fixture.rs:262:30 closure");
        "c20".to_string()
    });
    sink_string(r);
}

pub fn flow_map_arg_string_mpsc() {
    let _a = p("fixture.rs:269:8 flow_map_arg_string_mpsc");
    let ctx_s = source_string();
    let ctx_ch = std::sync::mpsc::channel::<String>();
    let ctx_tx = ctx_ch.0;
    let ctx_rx = ctx_ch.1;
    let ctx_h = std::thread::spawn(move || {
        let _a = p("fixture.rs:275:36 closure");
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
    let _a = p("fixture.rs:287:8 ctx_scope_se");
    let a: String = ctx_src;
    let u: String = "c30".to_string();
    let o = if crate::rt::d() {
        Some(a)
    } else {
        None
    };
    let m = o.map(|x| {
        let _a = p("fixture.rs:296:19 closure");
        x
    });
    let r = m.unwrap_or_else(|| {
        let _a = p("fixture.rs:300:30 closure");
        "c20".to_string()
    });
    sink_string(r);
}

pub fn flow_map_arg_string_scope() {
    let _a = p("fixture.rs:307:8 flow_map_arg_string_scope");
    let ctx_s = source_string();
    std::thread::scope(|s| {
        let _a = p("fixture.rs:310:25 closure");
        let ctx_h = s.spawn(|| {
            let _a = p("fixture.rs:312:29 closure");
            ctx_scope_se(ctx_s);
        });
        let ctx_r = ctx_h.join();
        ctx_r.unwrap();
    });
}

pub fn ctx_thread_sc(ctx_src: String) {
    let _a = p("fixture.rs:321:8 ctx_thread_sc");
    let a: String = "c10".to_string();
    let u: String = ctx_src;
    let o = if crate::rt::d() {
        Some(a)
    } else {
        None
    };
    let m = o.map(|x| {
        let _a = p("fixture.rs:330:19 closure");
        x
    });
    let r = m.unwrap_or_else(|| {
        let _a = p("fixture.rs:334:30 closure");
        "c20".to_string()
    });
    sink_string(r);
}

pub fn ctrl_2_thread() {
    let _a = p("fixture.rs:341:8 ctrl_2_thread");
    let ctx_s = source_string();
    let ctx_h = std::thread::spawn(move || {
        let _a = p("fixture.rs:344:36 closure");
        ctx_thread_sc(ctx_s);
    });
    let ctx_r = ctx_h.join();
    ctx_r.unwrap();
}

pub fn ctx_mpsc_sc(ctx_src: String) {
    let _a = p("fixture.rs:352:8 ctx_mpsc_sc");
    let a: String = "c10".to_string();
    let u: String = ctx_src;
    let o = if crate::rt::d() {
        Some(a)
    } else {
        None
    };
    let m = o.map(|x| {
        let _a = p("fixture.rs:361:19 closure");
        x
    });
    let r = m.unwrap_or_else(|| {
        let _a = p("fixture.rs:365:30 closure");
        "c20".to_string()
    });
    sink_string(r);
}

pub fn ctrl_2_mpsc() {
    let _a = p("fixture.rs:372:8 ctrl_2_mpsc");
    let ctx_s = source_string();
    let ctx_ch = std::sync::mpsc::channel::<String>();
    let ctx_tx = ctx_ch.0;
    let ctx_rx = ctx_ch.1;
    let ctx_h = std::thread::spawn(move || {
        let _a = p("fixture.rs:378:36 closure");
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
    let _a = p("fixture.rs:390:8 ctx_scope_sc");
    let a: String = "c10".to_string();
    let u: String = ctx_src;
    let o = if crate::rt::d() {
        Some(a)
    } else {
        None
    };
    let m = o.map(|x| {
        let _a = p("fixture.rs:399:19 closure");
        x
    });
    let r = m.unwrap_or_else(|| {
        let _a = p("fixture.rs:403:30 closure");
        "c20".to_string()
    });
    sink_string(r);
}

pub fn ctrl_2_scope() {
    let _a = p("fixture.rs:410:8 ctrl_2_scope");
    let ctx_s = source_string();
    std::thread::scope(|s| {
        let _a = p("fixture.rs:413:25 closure");
        let ctx_h = s.spawn(|| {
            let _a = p("fixture.rs:415:29 closure");
            ctx_scope_sc(ctx_s);
        });
        let ctx_r = ctx_h.join();
        ctx_r.unwrap();
    });
}
