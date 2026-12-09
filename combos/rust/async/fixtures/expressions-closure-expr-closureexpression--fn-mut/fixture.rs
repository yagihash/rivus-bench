use crate::rt::{p, t};

pub fn fixture() {
    let _a = p("fixture.rs:3:8 fixture");
    t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{d, sink, sink_string, source, source_string};

pub fn ctx_thread_e(ctx_src: i64) {
    let _a = p("fixture.rs:12:8 ctx_thread_e");
    let mut total: i64 = 20;
    let u: i64 = 30;
    let mut bump = |by: i64| {
        let _a = p("fixture.rs:16:20 closure");
        if crate::rt::d() {
            total = by;
        }
    };
    let a: i64 = ctx_src;
    bump(a);
    sink(total);
}

pub fn flow_arg_into_capture_thread() {
    let _a = p("fixture.rs:27:8 flow_arg_into_capture_thread");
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
    let mut total: i64 = 20;
    let u: i64 = 30;
    let mut bump = |by: i64| {
        let _a = p("fixture.rs:42:20 closure");
        if crate::rt::d() {
            total = by;
        }
    };
    let a: i64 = ctx_src;
    bump(a);
    sink(total);
}

pub fn flow_arg_into_capture_mpsc() {
    let _a = p("fixture.rs:53:8 flow_arg_into_capture_mpsc");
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
    let mut total: i64 = 20;
    let u: i64 = 30;
    let mut bump = |by: i64| {
        let _a = p("fixture.rs:75:20 closure");
        if crate::rt::d() {
            total = by;
        }
    };
    let a: i64 = ctx_src;
    bump(a);
    sink(total);
}

pub fn flow_arg_into_capture_scope() {
    let _a = p("fixture.rs:86:8 flow_arg_into_capture_scope");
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

pub fn ctx_thread_c(ctx_src: i64) {
    let _a = p("fixture.rs:100:8 ctx_thread_c");
    let mut total: i64 = 20;
    let u: i64 = ctx_src;
    let mut bump = |by: i64| {
        let _a = p("fixture.rs:104:20 closure");
        if crate::rt::d() {
            total = by;
        }
    };
    let a: i64 = 10;
    bump(a);
    sink(total);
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

pub fn ctx_mpsc_c(ctx_src: i64) {
    let _a = p("fixture.rs:126:8 ctx_mpsc_c");
    let mut total: i64 = 20;
    let u: i64 = ctx_src;
    let mut bump = |by: i64| {
        let _a = p("fixture.rs:130:20 closure");
        if crate::rt::d() {
            total = by;
        }
    };
    let a: i64 = 10;
    bump(a);
    sink(total);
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

pub fn ctx_scope_c(ctx_src: i64) {
    let _a = p("fixture.rs:159:8 ctx_scope_c");
    let mut total: i64 = 20;
    let u: i64 = ctx_src;
    let mut bump = |by: i64| {
        let _a = p("fixture.rs:163:20 closure");
        if crate::rt::d() {
            total = by;
        }
    };
    let a: i64 = 10;
    bump(a);
    sink(total);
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

pub fn ctx_thread_se(ctx_src: String) {
    let _a = p("fixture.rs:188:8 ctx_thread_se");
    let mut total: String = "c20".to_string();
    let u: String = "c30".to_string();
    let mut bump = |by: String| {
        let _a = p("fixture.rs:192:20 closure");
        if crate::rt::d() {
            total = by;
        }
    };
    let a: String = ctx_src;
    bump(a);
    sink_string(total);
}

pub fn flow_arg_into_capture_string_thread() {
    let _a = p("fixture.rs:203:8 flow_arg_into_capture_string_thread");
    let ctx_s = source_string();
    let ctx_h = std::thread::spawn(move || {
        let _a = p("fixture.rs:206:36 closure");
        ctx_thread_se(ctx_s);
    });
    let ctx_r = ctx_h.join();
    ctx_r.unwrap();
}

pub fn ctx_mpsc_se(ctx_src: String) {
    let _a = p("fixture.rs:214:8 ctx_mpsc_se");
    let mut total: String = "c20".to_string();
    let u: String = "c30".to_string();
    let mut bump = |by: String| {
        let _a = p("fixture.rs:218:20 closure");
        if crate::rt::d() {
            total = by;
        }
    };
    let a: String = ctx_src;
    bump(a);
    sink_string(total);
}

pub fn flow_arg_into_capture_string_mpsc() {
    let _a = p("fixture.rs:229:8 flow_arg_into_capture_string_mpsc");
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

pub fn ctx_scope_se(ctx_src: String) {
    let _a = p("fixture.rs:247:8 ctx_scope_se");
    let mut total: String = "c20".to_string();
    let u: String = "c30".to_string();
    let mut bump = |by: String| {
        let _a = p("fixture.rs:251:20 closure");
        if crate::rt::d() {
            total = by;
        }
    };
    let a: String = ctx_src;
    bump(a);
    sink_string(total);
}

pub fn flow_arg_into_capture_string_scope() {
    let _a = p("fixture.rs:262:8 flow_arg_into_capture_string_scope");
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

pub fn ctx_thread_sc(ctx_src: String) {
    let _a = p("fixture.rs:276:8 ctx_thread_sc");
    let mut total: String = "c20".to_string();
    let u: String = ctx_src;
    let mut bump = |by: String| {
        let _a = p("fixture.rs:280:20 closure");
        if crate::rt::d() {
            total = by;
        }
    };
    let a: String = "c10".to_string();
    bump(a);
    sink_string(total);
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

pub fn ctx_mpsc_sc(ctx_src: String) {
    let _a = p("fixture.rs:302:8 ctx_mpsc_sc");
    let mut total: String = "c20".to_string();
    let u: String = ctx_src;
    let mut bump = |by: String| {
        let _a = p("fixture.rs:306:20 closure");
        if crate::rt::d() {
            total = by;
        }
    };
    let a: String = "c10".to_string();
    bump(a);
    sink_string(total);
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

pub fn ctx_scope_sc(ctx_src: String) {
    let _a = p("fixture.rs:335:8 ctx_scope_sc");
    let mut total: String = "c20".to_string();
    let u: String = ctx_src;
    let mut bump = |by: String| {
        let _a = p("fixture.rs:339:20 closure");
        if crate::rt::d() {
            total = by;
        }
    };
    let a: String = "c10".to_string();
    bump(a);
    sink_string(total);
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
