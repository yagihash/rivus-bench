use crate::rt::{p, t};

pub fn fixture() {
    let _a = p("fixture.rs:3:8 fixture");
    t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{sink, sink_string, source, source_string};

pub fn ctx_thread_e(ctx_src: i64) {
    let _a = p("fixture.rs:12:8 ctx_thread_e");
    fn ov_first<T>(a: T, _b: T) -> T {
        let _a = p("fixture.rs:14:8 ov_first");
        a
    }
    let a: i64 = ctx_src;
    let b: i64 = 20;
    let r = ov_first(a, b);
    sink(r);
}

pub fn flow_arg_thread() {
    let _a = p("fixture.rs:24:8 flow_arg_thread");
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
    fn ov_first<T>(a: T, _b: T) -> T {
        let _a = p("fixture.rs:37:8 ov_first");
        a
    }
    let a: i64 = ctx_src;
    let b: i64 = 20;
    let r = ov_first(a, b);
    sink(r);
}

pub fn flow_arg_mpsc() {
    let _a = p("fixture.rs:47:8 flow_arg_mpsc");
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
    fn ov_first<T>(a: T, _b: T) -> T {
        let _a = p("fixture.rs:67:8 ov_first");
        a
    }
    let a: i64 = ctx_src;
    let b: i64 = 20;
    let r = ov_first(a, b);
    sink(r);
}

pub fn flow_arg_scope() {
    let _a = p("fixture.rs:77:8 flow_arg_scope");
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

pub fn ctx_thread_c(ctx_src: i64) {
    let _a = p("fixture.rs:91:8 ctx_thread_c");
    fn ov_first<T>(a: T, _b: T) -> T {
        let _a = p("fixture.rs:93:8 ov_first");
        a
    }
    let a: i64 = 10;
    let b: i64 = ctx_src;
    let r = ov_first(a, b);
    sink(r);
}

pub fn ctrl_1_thread() {
    let _a = p("fixture.rs:103:8 ctrl_1_thread");
    let ctx_s = source();
    let ctx_h = std::thread::spawn(move || {
        let _a = p("fixture.rs:106:36 closure");
        ctx_thread_c(ctx_s);
    });
    let ctx_r = ctx_h.join();
    ctx_r.unwrap();
}

pub fn ctx_mpsc_c(ctx_src: i64) {
    let _a = p("fixture.rs:114:8 ctx_mpsc_c");
    fn ov_first<T>(a: T, _b: T) -> T {
        let _a = p("fixture.rs:116:8 ov_first");
        a
    }
    let a: i64 = 10;
    let b: i64 = ctx_src;
    let r = ov_first(a, b);
    sink(r);
}

pub fn ctrl_1_mpsc() {
    let _a = p("fixture.rs:126:8 ctrl_1_mpsc");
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
    ctx_mpsc_c(ctx_v);
}

pub fn ctx_scope_c(ctx_src: i64) {
    let _a = p("fixture.rs:144:8 ctx_scope_c");
    fn ov_first<T>(a: T, _b: T) -> T {
        let _a = p("fixture.rs:146:8 ov_first");
        a
    }
    let a: i64 = 10;
    let b: i64 = ctx_src;
    let r = ov_first(a, b);
    sink(r);
}

pub fn ctrl_1_scope() {
    let _a = p("fixture.rs:156:8 ctrl_1_scope");
    let ctx_s = source();
    std::thread::scope(|s| {
        let _a = p("fixture.rs:159:25 closure");
        let ctx_h = s.spawn(|| {
            let _a = p("fixture.rs:161:29 closure");
            ctx_scope_c(ctx_s);
        });
        let ctx_r = ctx_h.join();
        ctx_r.unwrap();
    });
}

pub fn ctx_thread_se(ctx_src: String) {
    let _a = p("fixture.rs:170:8 ctx_thread_se");
    fn ov_first<T>(a: T, _b: T) -> T {
        let _a = p("fixture.rs:172:8 ov_first");
        a
    }
    let a: String = ctx_src;
    let b: String = "c20".to_string();
    let r = ov_first(a, b);
    sink_string(r);
}

pub fn flow_arg_string_thread() {
    let _a = p("fixture.rs:182:8 flow_arg_string_thread");
    let ctx_s = source_string();
    let ctx_h = std::thread::spawn(move || {
        let _a = p("fixture.rs:185:36 closure");
        ctx_thread_se(ctx_s);
    });
    let ctx_r = ctx_h.join();
    ctx_r.unwrap();
}

pub fn ctx_mpsc_se(ctx_src: String) {
    let _a = p("fixture.rs:193:8 ctx_mpsc_se");
    fn ov_first<T>(a: T, _b: T) -> T {
        let _a = p("fixture.rs:195:8 ov_first");
        a
    }
    let a: String = ctx_src;
    let b: String = "c20".to_string();
    let r = ov_first(a, b);
    sink_string(r);
}

pub fn flow_arg_string_mpsc() {
    let _a = p("fixture.rs:205:8 flow_arg_string_mpsc");
    let ctx_s = source_string();
    let ctx_ch = std::sync::mpsc::channel::<String>();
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
    ctx_mpsc_se(ctx_v);
}

pub fn ctx_scope_se(ctx_src: String) {
    let _a = p("fixture.rs:223:8 ctx_scope_se");
    fn ov_first<T>(a: T, _b: T) -> T {
        let _a = p("fixture.rs:225:8 ov_first");
        a
    }
    let a: String = ctx_src;
    let b: String = "c20".to_string();
    let r = ov_first(a, b);
    sink_string(r);
}

pub fn flow_arg_string_scope() {
    let _a = p("fixture.rs:235:8 flow_arg_string_scope");
    let ctx_s = source_string();
    std::thread::scope(|s| {
        let _a = p("fixture.rs:238:25 closure");
        let ctx_h = s.spawn(|| {
            let _a = p("fixture.rs:240:29 closure");
            ctx_scope_se(ctx_s);
        });
        let ctx_r = ctx_h.join();
        ctx_r.unwrap();
    });
}

pub fn ctx_thread_sc(ctx_src: String) {
    let _a = p("fixture.rs:249:8 ctx_thread_sc");
    fn ov_first<T>(a: T, _b: T) -> T {
        let _a = p("fixture.rs:251:8 ov_first");
        a
    }
    let a: String = "c10".to_string();
    let b: String = ctx_src;
    let r = ov_first(a, b);
    sink_string(r);
}

pub fn ctrl_2_thread() {
    let _a = p("fixture.rs:261:8 ctrl_2_thread");
    let ctx_s = source_string();
    let ctx_h = std::thread::spawn(move || {
        let _a = p("fixture.rs:264:36 closure");
        ctx_thread_sc(ctx_s);
    });
    let ctx_r = ctx_h.join();
    ctx_r.unwrap();
}

pub fn ctx_mpsc_sc(ctx_src: String) {
    let _a = p("fixture.rs:272:8 ctx_mpsc_sc");
    fn ov_first<T>(a: T, _b: T) -> T {
        let _a = p("fixture.rs:274:8 ov_first");
        a
    }
    let a: String = "c10".to_string();
    let b: String = ctx_src;
    let r = ov_first(a, b);
    sink_string(r);
}

pub fn ctrl_2_mpsc() {
    let _a = p("fixture.rs:284:8 ctrl_2_mpsc");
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
    ctx_mpsc_sc(ctx_v);
}

pub fn ctx_scope_sc(ctx_src: String) {
    let _a = p("fixture.rs:302:8 ctx_scope_sc");
    fn ov_first<T>(a: T, _b: T) -> T {
        let _a = p("fixture.rs:304:8 ov_first");
        a
    }
    let a: String = "c10".to_string();
    let b: String = ctx_src;
    let r = ov_first(a, b);
    sink_string(r);
}

pub fn ctrl_2_scope() {
    let _a = p("fixture.rs:314:8 ctrl_2_scope");
    let ctx_s = source_string();
    std::thread::scope(|s| {
        let _a = p("fixture.rs:317:25 closure");
        let ctx_h = s.spawn(|| {
            let _a = p("fixture.rs:319:29 closure");
            ctx_scope_sc(ctx_s);
        });
        let ctx_r = ctx_h.join();
        ctx_r.unwrap();
    });
}
