use crate::rt::{p, t};

pub fn fixture() {
    let _a = p("fixture.rs:3:8 fixture");
    t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{sink, sink_string, source, source_string};

pub fn ctx_thread_e(ctx_src: i64) {
    let _a = p("fixture.rs:12:8 ctx_thread_e");
    let a: i64 = ctx_src;
    let b: i64 = 20;
    let mut x: &i64 = &a;
    let r: &&i64 = &x;
    let &y = r;
    x = &b;
    let _u: i64 = 30;
    let z: i64 = y.clone() + x;
    sink(z);
}

pub fn flow_ref_copy_thread() {
    let _a = p("fixture.rs:25:8 flow_ref_copy_thread");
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
    let a: i64 = ctx_src;
    let b: i64 = 20;
    let mut x: &i64 = &a;
    let r: &&i64 = &x;
    let &y = r;
    x = &b;
    let _u: i64 = 30;
    let z: i64 = y.clone() + x;
    sink(z);
}

pub fn flow_ref_copy_mpsc() {
    let _a = p("fixture.rs:49:8 flow_ref_copy_mpsc");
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
    let a: i64 = ctx_src;
    let b: i64 = 20;
    let mut x: &i64 = &a;
    let r: &&i64 = &x;
    let &y = r;
    x = &b;
    let _u: i64 = 30;
    let z: i64 = y.clone() + x;
    sink(z);
}

pub fn flow_ref_copy_scope() {
    let _a = p("fixture.rs:80:8 flow_ref_copy_scope");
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
    let a: i64 = 10;
    let b: i64 = 20;
    let mut x: &i64 = &a;
    let r: &&i64 = &x;
    let &y = r;
    x = &b;
    let _u: i64 = ctx_src;
    let z: i64 = y.clone() + x;
    sink(z);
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
    let a: i64 = 10;
    let b: i64 = 20;
    let mut x: &i64 = &a;
    let r: &&i64 = &x;
    let &y = r;
    x = &b;
    let _u: i64 = ctx_src;
    let z: i64 = y.clone() + x;
    sink(z);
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
    let a: i64 = 10;
    let b: i64 = 20;
    let mut x: &i64 = &a;
    let r: &&i64 = &x;
    let &y = r;
    x = &b;
    let _u: i64 = ctx_src;
    let z: i64 = y.clone() + x;
    sink(z);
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
    let a: String = ctx_src;
    let b: String = "c20".to_string();
    let mut x: &String = &a;
    let r: &&String = &x;
    let &y = r;
    x = &b;
    let _u: String = "c30".to_string();
    let z: String = y.clone() + x;
    sink_string(z);
}

pub fn flow_ref_copy_string_thread() {
    let _a = p("fixture.rs:189:8 flow_ref_copy_string_thread");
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
    let a: String = ctx_src;
    let b: String = "c20".to_string();
    let mut x: &String = &a;
    let r: &&String = &x;
    let &y = r;
    x = &b;
    let _u: String = "c30".to_string();
    let z: String = y.clone() + x;
    sink_string(z);
}

pub fn flow_ref_copy_string_mpsc() {
    let _a = p("fixture.rs:213:8 flow_ref_copy_string_mpsc");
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
    let a: String = ctx_src;
    let b: String = "c20".to_string();
    let mut x: &String = &a;
    let r: &&String = &x;
    let &y = r;
    x = &b;
    let _u: String = "c30".to_string();
    let z: String = y.clone() + x;
    sink_string(z);
}

pub fn flow_ref_copy_string_scope() {
    let _a = p("fixture.rs:244:8 flow_ref_copy_string_scope");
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
    let a: String = "c10".to_string();
    let b: String = "c20".to_string();
    let mut x: &String = &a;
    let r: &&String = &x;
    let &y = r;
    x = &b;
    let _u: String = ctx_src;
    let z: String = y.clone() + x;
    sink_string(z);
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
    let a: String = "c10".to_string();
    let b: String = "c20".to_string();
    let mut x: &String = &a;
    let r: &&String = &x;
    let &y = r;
    x = &b;
    let _u: String = ctx_src;
    let z: String = y.clone() + x;
    sink_string(z);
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
    let a: String = "c10".to_string();
    let b: String = "c20".to_string();
    let mut x: &String = &a;
    let r: &&String = &x;
    let &y = r;
    x = &b;
    let _u: String = ctx_src;
    let z: String = y.clone() + x;
    sink_string(z);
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
