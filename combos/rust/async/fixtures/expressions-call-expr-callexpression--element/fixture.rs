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
    let fs: [fn(i64, i64) -> i64; 1] = [ov_first];
    let r = fs[0](a, b);
    sink(r);
}

pub fn flow_arg_thread() {
    let _a = p("fixture.rs:25:8 flow_arg_thread");
    let ctx_s = source();
    let ctx_h = std::thread::spawn(move || {
        let _a = p("fixture.rs:28:36 closure");
        ctx_thread_e(ctx_s);
    });
    let ctx_r = ctx_h.join();
    ctx_r.unwrap();
}

pub fn ctx_mpsc_e(ctx_src: i64) {
    let _a = p("fixture.rs:36:8 ctx_mpsc_e");
    fn ov_first<T>(a: T, _b: T) -> T {
        let _a = p("fixture.rs:38:8 ov_first");
        a
    }
    let a: i64 = ctx_src;
    let b: i64 = 20;
    let fs: [fn(i64, i64) -> i64; 1] = [ov_first];
    let r = fs[0](a, b);
    sink(r);
}

pub fn flow_arg_mpsc() {
    let _a = p("fixture.rs:49:8 flow_arg_mpsc");
    let ctx_s = source();
    let ctx_ch = std::sync::mpsc::channel::<i64>();
    let ctx_tx = ctx_ch.0;
    let ctx_rx = ctx_ch.1;
    let ctx_h = std::thread::spawn(move || {
        let _a = p("fixture.rs:55:36 closure");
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
    let _a = p("fixture.rs:67:8 ctx_scope_e");
    fn ov_first<T>(a: T, _b: T) -> T {
        let _a = p("fixture.rs:69:8 ov_first");
        a
    }
    let a: i64 = ctx_src;
    let b: i64 = 20;
    let fs: [fn(i64, i64) -> i64; 1] = [ov_first];
    let r = fs[0](a, b);
    sink(r);
}

pub fn flow_arg_scope() {
    let _a = p("fixture.rs:80:8 flow_arg_scope");
    let ctx_s = source();
    std::thread::scope(|s| {
        let _a = p("fixture.rs:83:25 closure");
        let ctx_h = s.spawn(|| {
            let _a = p("fixture.rs:85:29 closure");
            ctx_scope_e(ctx_s);
        });
        let ctx_r = ctx_h.join();
        ctx_r.unwrap();
    });
}

pub fn ctx_thread_c(ctx_src: i64) {
    let _a = p("fixture.rs:94:8 ctx_thread_c");
    fn ov_first<T>(a: T, _b: T) -> T {
        let _a = p("fixture.rs:96:8 ov_first");
        a
    }
    let a: i64 = 10;
    let b: i64 = ctx_src;
    let fs: [fn(i64, i64) -> i64; 1] = [ov_first];
    let r = fs[0](a, b);
    sink(r);
}

pub fn ctrl_1_thread() {
    let _a = p("fixture.rs:107:8 ctrl_1_thread");
    let ctx_s = source();
    let ctx_h = std::thread::spawn(move || {
        let _a = p("fixture.rs:110:36 closure");
        ctx_thread_c(ctx_s);
    });
    let ctx_r = ctx_h.join();
    ctx_r.unwrap();
}

pub fn ctx_mpsc_c(ctx_src: i64) {
    let _a = p("fixture.rs:118:8 ctx_mpsc_c");
    fn ov_first<T>(a: T, _b: T) -> T {
        let _a = p("fixture.rs:120:8 ov_first");
        a
    }
    let a: i64 = 10;
    let b: i64 = ctx_src;
    let fs: [fn(i64, i64) -> i64; 1] = [ov_first];
    let r = fs[0](a, b);
    sink(r);
}

pub fn ctrl_1_mpsc() {
    let _a = p("fixture.rs:131:8 ctrl_1_mpsc");
    let ctx_s = source();
    let ctx_ch = std::sync::mpsc::channel::<i64>();
    let ctx_tx = ctx_ch.0;
    let ctx_rx = ctx_ch.1;
    let ctx_h = std::thread::spawn(move || {
        let _a = p("fixture.rs:137:36 closure");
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
    let _a = p("fixture.rs:149:8 ctx_scope_c");
    fn ov_first<T>(a: T, _b: T) -> T {
        let _a = p("fixture.rs:151:8 ov_first");
        a
    }
    let a: i64 = 10;
    let b: i64 = ctx_src;
    let fs: [fn(i64, i64) -> i64; 1] = [ov_first];
    let r = fs[0](a, b);
    sink(r);
}

pub fn ctrl_1_scope() {
    let _a = p("fixture.rs:162:8 ctrl_1_scope");
    let ctx_s = source();
    std::thread::scope(|s| {
        let _a = p("fixture.rs:165:25 closure");
        let ctx_h = s.spawn(|| {
            let _a = p("fixture.rs:167:29 closure");
            ctx_scope_c(ctx_s);
        });
        let ctx_r = ctx_h.join();
        ctx_r.unwrap();
    });
}

pub fn ctx_thread_se(ctx_src: String) {
    let _a = p("fixture.rs:176:8 ctx_thread_se");
    fn ov_first<T>(a: T, _b: T) -> T {
        let _a = p("fixture.rs:178:8 ov_first");
        a
    }
    let a: String = ctx_src;
    let b: String = "c20".to_string();
    let fs: [fn(String, String) -> String; 1] = [ov_first];
    let r = fs[0](a, b);
    sink_string(r);
}

pub fn flow_arg_string_thread() {
    let _a = p("fixture.rs:189:8 flow_arg_string_thread");
    let ctx_s = source_string();
    let ctx_h = std::thread::spawn(move || {
        let _a = p("fixture.rs:192:36 closure");
        ctx_thread_se(ctx_s);
    });
    let ctx_r = ctx_h.join();
    ctx_r.unwrap();
}

pub fn ctx_mpsc_se(ctx_src: String) {
    let _a = p("fixture.rs:200:8 ctx_mpsc_se");
    fn ov_first<T>(a: T, _b: T) -> T {
        let _a = p("fixture.rs:202:8 ov_first");
        a
    }
    let a: String = ctx_src;
    let b: String = "c20".to_string();
    let fs: [fn(String, String) -> String; 1] = [ov_first];
    let r = fs[0](a, b);
    sink_string(r);
}

pub fn flow_arg_string_mpsc() {
    let _a = p("fixture.rs:213:8 flow_arg_string_mpsc");
    let ctx_s = source_string();
    let ctx_ch = std::sync::mpsc::channel::<String>();
    let ctx_tx = ctx_ch.0;
    let ctx_rx = ctx_ch.1;
    let ctx_h = std::thread::spawn(move || {
        let _a = p("fixture.rs:219:36 closure");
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
    let _a = p("fixture.rs:231:8 ctx_scope_se");
    fn ov_first<T>(a: T, _b: T) -> T {
        let _a = p("fixture.rs:233:8 ov_first");
        a
    }
    let a: String = ctx_src;
    let b: String = "c20".to_string();
    let fs: [fn(String, String) -> String; 1] = [ov_first];
    let r = fs[0](a, b);
    sink_string(r);
}

pub fn flow_arg_string_scope() {
    let _a = p("fixture.rs:244:8 flow_arg_string_scope");
    let ctx_s = source_string();
    std::thread::scope(|s| {
        let _a = p("fixture.rs:247:25 closure");
        let ctx_h = s.spawn(|| {
            let _a = p("fixture.rs:249:29 closure");
            ctx_scope_se(ctx_s);
        });
        let ctx_r = ctx_h.join();
        ctx_r.unwrap();
    });
}

pub fn ctx_thread_sc(ctx_src: String) {
    let _a = p("fixture.rs:258:8 ctx_thread_sc");
    fn ov_first<T>(a: T, _b: T) -> T {
        let _a = p("fixture.rs:260:8 ov_first");
        a
    }
    let a: String = "c10".to_string();
    let b: String = ctx_src;
    let fs: [fn(String, String) -> String; 1] = [ov_first];
    let r = fs[0](a, b);
    sink_string(r);
}

pub fn ctrl_2_thread() {
    let _a = p("fixture.rs:271:8 ctrl_2_thread");
    let ctx_s = source_string();
    let ctx_h = std::thread::spawn(move || {
        let _a = p("fixture.rs:274:36 closure");
        ctx_thread_sc(ctx_s);
    });
    let ctx_r = ctx_h.join();
    ctx_r.unwrap();
}

pub fn ctx_mpsc_sc(ctx_src: String) {
    let _a = p("fixture.rs:282:8 ctx_mpsc_sc");
    fn ov_first<T>(a: T, _b: T) -> T {
        let _a = p("fixture.rs:284:8 ov_first");
        a
    }
    let a: String = "c10".to_string();
    let b: String = ctx_src;
    let fs: [fn(String, String) -> String; 1] = [ov_first];
    let r = fs[0](a, b);
    sink_string(r);
}

pub fn ctrl_2_mpsc() {
    let _a = p("fixture.rs:295:8 ctrl_2_mpsc");
    let ctx_s = source_string();
    let ctx_ch = std::sync::mpsc::channel::<String>();
    let ctx_tx = ctx_ch.0;
    let ctx_rx = ctx_ch.1;
    let ctx_h = std::thread::spawn(move || {
        let _a = p("fixture.rs:301:36 closure");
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
    let _a = p("fixture.rs:313:8 ctx_scope_sc");
    fn ov_first<T>(a: T, _b: T) -> T {
        let _a = p("fixture.rs:315:8 ov_first");
        a
    }
    let a: String = "c10".to_string();
    let b: String = ctx_src;
    let fs: [fn(String, String) -> String; 1] = [ov_first];
    let r = fs[0](a, b);
    sink_string(r);
}

pub fn ctrl_2_scope() {
    let _a = p("fixture.rs:326:8 ctrl_2_scope");
    let ctx_s = source_string();
    std::thread::scope(|s| {
        let _a = p("fixture.rs:329:25 closure");
        let ctx_h = s.spawn(|| {
            let _a = p("fixture.rs:331:29 closure");
            ctx_scope_sc(ctx_s);
        });
        let ctx_r = ctx_h.join();
        ctx_r.unwrap();
    });
}
