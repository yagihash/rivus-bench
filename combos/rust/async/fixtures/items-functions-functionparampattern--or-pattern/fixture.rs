use crate::rt::{p, t};

pub fn fixture() {
    let _a = p("fixture.rs:3:8 fixture");
    t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{d, sink, sink_string, source, source_string};

fn flow_ok_arm_thread_open(
    (Ok(x)
    | Err(x)): Result<i64, i64>,
) -> i64 {
    let _a = p("fixture.rs:12:4 flow_ok_arm_thread_open");
    x
}

pub fn ctx_thread_e(ctx_src: i64) {
    let _a = p("fixture.rs:20:8 ctx_thread_e");
    let a: i64 = ctx_src;
    let b: i64 = 20;
    let u: i64 = 30;
    let v: Result<i64, i64>;
    if d() {
        v = Ok(a);
    } else {
        v = Err(b);
    }
    let r = flow_ok_arm_thread_open(v);
    sink(r);
}

pub fn flow_ok_arm_thread() {
    let _a = p("fixture.rs:35:8 flow_ok_arm_thread");
    let ctx_s = source();
    let ctx_h = std::thread::spawn(move || {
        let _a = p("fixture.rs:38:36 closure");
        ctx_thread_e(ctx_s);
    });
    let ctx_r = ctx_h.join();
    ctx_r.unwrap();
}

fn flow_ok_arm_mpsc_open(
    (Ok(x)
    | Err(x)): Result<i64, i64>,
) -> i64 {
    let _a = p("fixture.rs:46:4 flow_ok_arm_mpsc_open");
    x
}

pub fn ctx_mpsc_e(ctx_src: i64) {
    let _a = p("fixture.rs:54:8 ctx_mpsc_e");
    let a: i64 = ctx_src;
    let b: i64 = 20;
    let u: i64 = 30;
    let v: Result<i64, i64>;
    if d() {
        v = Ok(a);
    } else {
        v = Err(b);
    }
    let r = flow_ok_arm_mpsc_open(v);
    sink(r);
}

pub fn flow_ok_arm_mpsc() {
    let _a = p("fixture.rs:69:8 flow_ok_arm_mpsc");
    let ctx_s = source();
    let ctx_ch = std::sync::mpsc::channel::<i64>();
    let ctx_tx = ctx_ch.0;
    let ctx_rx = ctx_ch.1;
    let ctx_h = std::thread::spawn(move || {
        let _a = p("fixture.rs:75:36 closure");
        let ctx_sent = ctx_tx.send(ctx_s);
        ctx_sent.unwrap();
    });
    let ctx_got = ctx_rx.recv();
    let ctx_v = ctx_got.unwrap();
    let ctx_r = ctx_h.join();
    ctx_r.unwrap();
    ctx_mpsc_e(ctx_v);
}

fn flow_ok_arm_scope_open(
    (Ok(x)
    | Err(x)): Result<i64, i64>,
) -> i64 {
    let _a = p("fixture.rs:87:4 flow_ok_arm_scope_open");
    x
}

pub fn ctx_scope_e(ctx_src: i64) {
    let _a = p("fixture.rs:95:8 ctx_scope_e");
    let a: i64 = ctx_src;
    let b: i64 = 20;
    let u: i64 = 30;
    let v: Result<i64, i64>;
    if d() {
        v = Ok(a);
    } else {
        v = Err(b);
    }
    let r = flow_ok_arm_scope_open(v);
    sink(r);
}

pub fn flow_ok_arm_scope() {
    let _a = p("fixture.rs:110:8 flow_ok_arm_scope");
    let ctx_s = source();
    std::thread::scope(|s| {
        let _a = p("fixture.rs:113:25 closure");
        let ctx_h = s.spawn(|| {
            let _a = p("fixture.rs:115:29 closure");
            ctx_scope_e(ctx_s);
        });
        let ctx_r = ctx_h.join();
        ctx_r.unwrap();
    });
}

fn ctrl_1_thread_open(
    (Ok(x)
    | Err(x)): Result<i64, i64>,
) -> i64 {
    let _a = p("fixture.rs:124:4 ctrl_1_thread_open");
    x
}

pub fn ctx_thread_c(ctx_src: i64) {
    let _a = p("fixture.rs:132:8 ctx_thread_c");
    let a: i64 = 10;
    let b: i64 = 20;
    let u: i64 = ctx_src;
    let v: Result<i64, i64>;
    if d() {
        v = Ok(a);
    } else {
        v = Err(b);
    }
    let r = ctrl_1_thread_open(v);
    sink(r);
}

pub fn ctrl_1_thread() {
    let _a = p("fixture.rs:147:8 ctrl_1_thread");
    let ctx_s = source();
    let ctx_h = std::thread::spawn(move || {
        let _a = p("fixture.rs:150:36 closure");
        ctx_thread_c(ctx_s);
    });
    let ctx_r = ctx_h.join();
    ctx_r.unwrap();
}

fn ctrl_1_mpsc_open(
    (Ok(x)
    | Err(x)): Result<i64, i64>,
) -> i64 {
    let _a = p("fixture.rs:158:4 ctrl_1_mpsc_open");
    x
}

pub fn ctx_mpsc_c(ctx_src: i64) {
    let _a = p("fixture.rs:166:8 ctx_mpsc_c");
    let a: i64 = 10;
    let b: i64 = 20;
    let u: i64 = ctx_src;
    let v: Result<i64, i64>;
    if d() {
        v = Ok(a);
    } else {
        v = Err(b);
    }
    let r = ctrl_1_mpsc_open(v);
    sink(r);
}

pub fn ctrl_1_mpsc() {
    let _a = p("fixture.rs:181:8 ctrl_1_mpsc");
    let ctx_s = source();
    let ctx_ch = std::sync::mpsc::channel::<i64>();
    let ctx_tx = ctx_ch.0;
    let ctx_rx = ctx_ch.1;
    let ctx_h = std::thread::spawn(move || {
        let _a = p("fixture.rs:187:36 closure");
        let ctx_sent = ctx_tx.send(ctx_s);
        ctx_sent.unwrap();
    });
    let ctx_got = ctx_rx.recv();
    let ctx_v = ctx_got.unwrap();
    let ctx_r = ctx_h.join();
    ctx_r.unwrap();
    ctx_mpsc_c(ctx_v);
}

fn ctrl_1_scope_open(
    (Ok(x)
    | Err(x)): Result<i64, i64>,
) -> i64 {
    let _a = p("fixture.rs:199:4 ctrl_1_scope_open");
    x
}

pub fn ctx_scope_c(ctx_src: i64) {
    let _a = p("fixture.rs:207:8 ctx_scope_c");
    let a: i64 = 10;
    let b: i64 = 20;
    let u: i64 = ctx_src;
    let v: Result<i64, i64>;
    if d() {
        v = Ok(a);
    } else {
        v = Err(b);
    }
    let r = ctrl_1_scope_open(v);
    sink(r);
}

pub fn ctrl_1_scope() {
    let _a = p("fixture.rs:222:8 ctrl_1_scope");
    let ctx_s = source();
    std::thread::scope(|s| {
        let _a = p("fixture.rs:225:25 closure");
        let ctx_h = s.spawn(|| {
            let _a = p("fixture.rs:227:29 closure");
            ctx_scope_c(ctx_s);
        });
        let ctx_r = ctx_h.join();
        ctx_r.unwrap();
    });
}

fn flow_ok_arm_string_thread_open(
    (Ok(x)
    | Err(x)): Result<String, String>,
) -> String {
    let _a = p("fixture.rs:236:4 flow_ok_arm_string_thread_open");
    x
}

pub fn ctx_thread_se(ctx_src: String) {
    let _a = p("fixture.rs:244:8 ctx_thread_se");
    let a: String = ctx_src;
    let b: String = "c20".to_string();
    let u: String = "c30".to_string();
    let v: Result<String, String>;
    if d() {
        v = Ok(a);
    } else {
        v = Err(b);
    }
    let r = flow_ok_arm_string_thread_open(v);
    sink_string(r);
}

pub fn flow_ok_arm_string_thread() {
    let _a = p("fixture.rs:259:8 flow_ok_arm_string_thread");
    let ctx_s = source_string();
    let ctx_h = std::thread::spawn(move || {
        let _a = p("fixture.rs:262:36 closure");
        ctx_thread_se(ctx_s);
    });
    let ctx_r = ctx_h.join();
    ctx_r.unwrap();
}

fn flow_ok_arm_string_mpsc_open(
    (Ok(x)
    | Err(x)): Result<String, String>,
) -> String {
    let _a = p("fixture.rs:270:4 flow_ok_arm_string_mpsc_open");
    x
}

pub fn ctx_mpsc_se(ctx_src: String) {
    let _a = p("fixture.rs:278:8 ctx_mpsc_se");
    let a: String = ctx_src;
    let b: String = "c20".to_string();
    let u: String = "c30".to_string();
    let v: Result<String, String>;
    if d() {
        v = Ok(a);
    } else {
        v = Err(b);
    }
    let r = flow_ok_arm_string_mpsc_open(v);
    sink_string(r);
}

pub fn flow_ok_arm_string_mpsc() {
    let _a = p("fixture.rs:293:8 flow_ok_arm_string_mpsc");
    let ctx_s = source_string();
    let ctx_ch = std::sync::mpsc::channel::<String>();
    let ctx_tx = ctx_ch.0;
    let ctx_rx = ctx_ch.1;
    let ctx_h = std::thread::spawn(move || {
        let _a = p("fixture.rs:299:36 closure");
        let ctx_sent = ctx_tx.send(ctx_s);
        ctx_sent.unwrap();
    });
    let ctx_got = ctx_rx.recv();
    let ctx_v = ctx_got.unwrap();
    let ctx_r = ctx_h.join();
    ctx_r.unwrap();
    ctx_mpsc_se(ctx_v);
}

fn flow_ok_arm_string_scope_open(
    (Ok(x)
    | Err(x)): Result<String, String>,
) -> String {
    let _a = p("fixture.rs:311:4 flow_ok_arm_string_scope_open");
    x
}

pub fn ctx_scope_se(ctx_src: String) {
    let _a = p("fixture.rs:319:8 ctx_scope_se");
    let a: String = ctx_src;
    let b: String = "c20".to_string();
    let u: String = "c30".to_string();
    let v: Result<String, String>;
    if d() {
        v = Ok(a);
    } else {
        v = Err(b);
    }
    let r = flow_ok_arm_string_scope_open(v);
    sink_string(r);
}

pub fn flow_ok_arm_string_scope() {
    let _a = p("fixture.rs:334:8 flow_ok_arm_string_scope");
    let ctx_s = source_string();
    std::thread::scope(|s| {
        let _a = p("fixture.rs:337:25 closure");
        let ctx_h = s.spawn(|| {
            let _a = p("fixture.rs:339:29 closure");
            ctx_scope_se(ctx_s);
        });
        let ctx_r = ctx_h.join();
        ctx_r.unwrap();
    });
}

fn ctrl_2_thread_open(
    (Ok(x)
    | Err(x)): Result<String, String>,
) -> String {
    let _a = p("fixture.rs:348:4 ctrl_2_thread_open");
    x
}

pub fn ctx_thread_sc(ctx_src: String) {
    let _a = p("fixture.rs:356:8 ctx_thread_sc");
    let a: String = "c10".to_string();
    let b: String = "c20".to_string();
    let u: String = ctx_src;
    let v: Result<String, String>;
    if d() {
        v = Ok(a);
    } else {
        v = Err(b);
    }
    let r = ctrl_2_thread_open(v);
    sink_string(r);
}

pub fn ctrl_2_thread() {
    let _a = p("fixture.rs:371:8 ctrl_2_thread");
    let ctx_s = source_string();
    let ctx_h = std::thread::spawn(move || {
        let _a = p("fixture.rs:374:36 closure");
        ctx_thread_sc(ctx_s);
    });
    let ctx_r = ctx_h.join();
    ctx_r.unwrap();
}

fn ctrl_2_mpsc_open(
    (Ok(x)
    | Err(x)): Result<String, String>,
) -> String {
    let _a = p("fixture.rs:382:4 ctrl_2_mpsc_open");
    x
}

pub fn ctx_mpsc_sc(ctx_src: String) {
    let _a = p("fixture.rs:390:8 ctx_mpsc_sc");
    let a: String = "c10".to_string();
    let b: String = "c20".to_string();
    let u: String = ctx_src;
    let v: Result<String, String>;
    if d() {
        v = Ok(a);
    } else {
        v = Err(b);
    }
    let r = ctrl_2_mpsc_open(v);
    sink_string(r);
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

fn ctrl_2_scope_open(
    (Ok(x)
    | Err(x)): Result<String, String>,
) -> String {
    let _a = p("fixture.rs:423:4 ctrl_2_scope_open");
    x
}

pub fn ctx_scope_sc(ctx_src: String) {
    let _a = p("fixture.rs:431:8 ctx_scope_sc");
    let a: String = "c10".to_string();
    let b: String = "c20".to_string();
    let u: String = ctx_src;
    let v: Result<String, String>;
    if d() {
        v = Ok(a);
    } else {
        v = Err(b);
    }
    let r = ctrl_2_scope_open(v);
    sink_string(r);
}

pub fn ctrl_2_scope() {
    let _a = p("fixture.rs:446:8 ctrl_2_scope");
    let ctx_s = source_string();
    std::thread::scope(|s| {
        let _a = p("fixture.rs:449:25 closure");
        let ctx_h = s.spawn(|| {
            let _a = p("fixture.rs:451:29 closure");
            ctx_scope_sc(ctx_s);
        });
        let ctx_r = ctx_h.join();
        ctx_r.unwrap();
    });
}
