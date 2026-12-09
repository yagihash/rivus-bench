use crate::rt::{p, t};

pub fn fixture() {
    let _a = p("fixture.rs:3:8 fixture");
    t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{sink, sink_string, source, source_string};

fn flow_elem_thread_first<const N: usize>(a: [i64; N]) -> i64 {
    let _a = p("fixture.rs:12:4 flow_elem_thread_first");
    let _n = N;
    a[0].clone()
}

pub fn ctx_thread_e(ctx_src: i64) {
    let _a = p("fixture.rs:18:8 ctx_thread_e");
    let a: i64 = ctx_src;
    let u: i64 = 20;
    let arr: [i64; 2] = [a, u];
    let r = flow_elem_thread_first(arr);
    sink(r);
}

pub fn flow_elem_thread() {
    let _a = p("fixture.rs:27:8 flow_elem_thread");
    let ctx_s = source();
    let ctx_h = std::thread::spawn(move || {
        let _a = p("fixture.rs:30:36 closure");
        ctx_thread_e(ctx_s);
    });
    let ctx_r = ctx_h.join();
    ctx_r.unwrap();
}

fn flow_elem_mpsc_first<const N: usize>(a: [i64; N]) -> i64 {
    let _a = p("fixture.rs:38:4 flow_elem_mpsc_first");
    let _n = N;
    a[0].clone()
}

pub fn ctx_mpsc_e(ctx_src: i64) {
    let _a = p("fixture.rs:44:8 ctx_mpsc_e");
    let a: i64 = ctx_src;
    let u: i64 = 20;
    let arr: [i64; 2] = [a, u];
    let r = flow_elem_mpsc_first(arr);
    sink(r);
}

pub fn flow_elem_mpsc() {
    let _a = p("fixture.rs:53:8 flow_elem_mpsc");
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

fn flow_elem_scope_first<const N: usize>(a: [i64; N]) -> i64 {
    let _a = p("fixture.rs:71:4 flow_elem_scope_first");
    let _n = N;
    a[0].clone()
}

pub fn ctx_scope_e(ctx_src: i64) {
    let _a = p("fixture.rs:77:8 ctx_scope_e");
    let a: i64 = ctx_src;
    let u: i64 = 20;
    let arr: [i64; 2] = [a, u];
    let r = flow_elem_scope_first(arr);
    sink(r);
}

pub fn flow_elem_scope() {
    let _a = p("fixture.rs:86:8 flow_elem_scope");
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

fn ctrl_1_thread_first<const N: usize>(a: [i64; N]) -> i64 {
    let _a = p("fixture.rs:100:4 ctrl_1_thread_first");
    let _n = N;
    a[0].clone()
}

pub fn ctx_thread_c(ctx_src: i64) {
    let _a = p("fixture.rs:106:8 ctx_thread_c");
    let a: i64 = 10;
    let u: i64 = ctx_src;
    let arr: [i64; 2] = [a, u];
    let r = ctrl_1_thread_first(arr);
    sink(r);
}

pub fn ctrl_1_thread() {
    let _a = p("fixture.rs:115:8 ctrl_1_thread");
    let ctx_s = source();
    let ctx_h = std::thread::spawn(move || {
        let _a = p("fixture.rs:118:36 closure");
        ctx_thread_c(ctx_s);
    });
    let ctx_r = ctx_h.join();
    ctx_r.unwrap();
}

fn ctrl_1_mpsc_first<const N: usize>(a: [i64; N]) -> i64 {
    let _a = p("fixture.rs:126:4 ctrl_1_mpsc_first");
    let _n = N;
    a[0].clone()
}

pub fn ctx_mpsc_c(ctx_src: i64) {
    let _a = p("fixture.rs:132:8 ctx_mpsc_c");
    let a: i64 = 10;
    let u: i64 = ctx_src;
    let arr: [i64; 2] = [a, u];
    let r = ctrl_1_mpsc_first(arr);
    sink(r);
}

pub fn ctrl_1_mpsc() {
    let _a = p("fixture.rs:141:8 ctrl_1_mpsc");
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
    ctx_mpsc_c(ctx_v);
}

fn ctrl_1_scope_first<const N: usize>(a: [i64; N]) -> i64 {
    let _a = p("fixture.rs:159:4 ctrl_1_scope_first");
    let _n = N;
    a[0].clone()
}

pub fn ctx_scope_c(ctx_src: i64) {
    let _a = p("fixture.rs:165:8 ctx_scope_c");
    let a: i64 = 10;
    let u: i64 = ctx_src;
    let arr: [i64; 2] = [a, u];
    let r = ctrl_1_scope_first(arr);
    sink(r);
}

pub fn ctrl_1_scope() {
    let _a = p("fixture.rs:174:8 ctrl_1_scope");
    let ctx_s = source();
    std::thread::scope(|s| {
        let _a = p("fixture.rs:177:25 closure");
        let ctx_h = s.spawn(|| {
            let _a = p("fixture.rs:179:29 closure");
            ctx_scope_c(ctx_s);
        });
        let ctx_r = ctx_h.join();
        ctx_r.unwrap();
    });
}

fn flow_elem_string_thread_first<const N: usize>(a: [String; N]) -> String {
    let _a = p("fixture.rs:188:4 flow_elem_string_thread_first");
    let _n = N;
    a[0].clone()
}

pub fn ctx_thread_se(ctx_src: String) {
    let _a = p("fixture.rs:194:8 ctx_thread_se");
    let a: String = ctx_src;
    let u: String = "c20".to_string();
    let arr: [String; 2] = [a, u];
    let r = flow_elem_string_thread_first(arr);
    sink_string(r);
}

pub fn flow_elem_string_thread() {
    let _a = p("fixture.rs:203:8 flow_elem_string_thread");
    let ctx_s = source_string();
    let ctx_h = std::thread::spawn(move || {
        let _a = p("fixture.rs:206:36 closure");
        ctx_thread_se(ctx_s);
    });
    let ctx_r = ctx_h.join();
    ctx_r.unwrap();
}

fn flow_elem_string_mpsc_first<const N: usize>(a: [String; N]) -> String {
    let _a = p("fixture.rs:214:4 flow_elem_string_mpsc_first");
    let _n = N;
    a[0].clone()
}

pub fn ctx_mpsc_se(ctx_src: String) {
    let _a = p("fixture.rs:220:8 ctx_mpsc_se");
    let a: String = ctx_src;
    let u: String = "c20".to_string();
    let arr: [String; 2] = [a, u];
    let r = flow_elem_string_mpsc_first(arr);
    sink_string(r);
}

pub fn flow_elem_string_mpsc() {
    let _a = p("fixture.rs:229:8 flow_elem_string_mpsc");
    let ctx_s = source_string();
    let ctx_ch = std::sync::mpsc::channel::<String>();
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
    ctx_mpsc_se(ctx_v);
}

fn flow_elem_string_scope_first<const N: usize>(a: [String; N]) -> String {
    let _a = p("fixture.rs:247:4 flow_elem_string_scope_first");
    let _n = N;
    a[0].clone()
}

pub fn ctx_scope_se(ctx_src: String) {
    let _a = p("fixture.rs:253:8 ctx_scope_se");
    let a: String = ctx_src;
    let u: String = "c20".to_string();
    let arr: [String; 2] = [a, u];
    let r = flow_elem_string_scope_first(arr);
    sink_string(r);
}

pub fn flow_elem_string_scope() {
    let _a = p("fixture.rs:262:8 flow_elem_string_scope");
    let ctx_s = source_string();
    std::thread::scope(|s| {
        let _a = p("fixture.rs:265:25 closure");
        let ctx_h = s.spawn(|| {
            let _a = p("fixture.rs:267:29 closure");
            ctx_scope_se(ctx_s);
        });
        let ctx_r = ctx_h.join();
        ctx_r.unwrap();
    });
}

fn ctrl_2_thread_first<const N: usize>(a: [String; N]) -> String {
    let _a = p("fixture.rs:276:4 ctrl_2_thread_first");
    let _n = N;
    a[0].clone()
}

pub fn ctx_thread_sc(ctx_src: String) {
    let _a = p("fixture.rs:282:8 ctx_thread_sc");
    let a: String = "c10".to_string();
    let u: String = ctx_src;
    let arr: [String; 2] = [a, u];
    let r = ctrl_2_thread_first(arr);
    sink_string(r);
}

pub fn ctrl_2_thread() {
    let _a = p("fixture.rs:291:8 ctrl_2_thread");
    let ctx_s = source_string();
    let ctx_h = std::thread::spawn(move || {
        let _a = p("fixture.rs:294:36 closure");
        ctx_thread_sc(ctx_s);
    });
    let ctx_r = ctx_h.join();
    ctx_r.unwrap();
}

fn ctrl_2_mpsc_first<const N: usize>(a: [String; N]) -> String {
    let _a = p("fixture.rs:302:4 ctrl_2_mpsc_first");
    let _n = N;
    a[0].clone()
}

pub fn ctx_mpsc_sc(ctx_src: String) {
    let _a = p("fixture.rs:308:8 ctx_mpsc_sc");
    let a: String = "c10".to_string();
    let u: String = ctx_src;
    let arr: [String; 2] = [a, u];
    let r = ctrl_2_mpsc_first(arr);
    sink_string(r);
}

pub fn ctrl_2_mpsc() {
    let _a = p("fixture.rs:317:8 ctrl_2_mpsc");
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
    ctx_mpsc_sc(ctx_v);
}

fn ctrl_2_scope_first<const N: usize>(a: [String; N]) -> String {
    let _a = p("fixture.rs:335:4 ctrl_2_scope_first");
    let _n = N;
    a[0].clone()
}

pub fn ctx_scope_sc(ctx_src: String) {
    let _a = p("fixture.rs:341:8 ctx_scope_sc");
    let a: String = "c10".to_string();
    let u: String = ctx_src;
    let arr: [String; 2] = [a, u];
    let r = ctrl_2_scope_first(arr);
    sink_string(r);
}

pub fn ctrl_2_scope() {
    let _a = p("fixture.rs:350:8 ctrl_2_scope");
    let ctx_s = source_string();
    std::thread::scope(|s| {
        let _a = p("fixture.rs:353:25 closure");
        let ctx_h = s.spawn(|| {
            let _a = p("fixture.rs:355:29 closure");
            ctx_scope_sc(ctx_s);
        });
        let ctx_r = ctx_h.join();
        ctx_r.unwrap();
    });
}
