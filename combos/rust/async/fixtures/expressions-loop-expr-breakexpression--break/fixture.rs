use crate::rt::{p, t};

pub fn fixture() {
    let _a = p("fixture.rs:3:8 fixture");
    t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{d, sink, sink_string, source, source_string};

pub fn ctx_thread_e(ctx_src: i64) {
    let _a = p("fixture.rs:12:8 ctx_thread_e");
    let k: bool = d() || 30 < 0;
    let _u: i64 = 40;
    let mut x: i64;
    loop {
        x = ctx_src;
        if k {
            break;
        }
        x = 20;
        break;
    }
    sink(x);
}

pub fn flow_break_early_thread() {
    let _a = p("fixture.rs:28:8 flow_break_early_thread");
    let ctx_s = source();
    let ctx_h = std::thread::spawn(move || {
        let _a = p("fixture.rs:31:36 closure");
        ctx_thread_e(ctx_s);
    });
    let ctx_r = ctx_h.join();
    ctx_r.unwrap();
}

pub fn ctx_mpsc_e(ctx_src: i64) {
    let _a = p("fixture.rs:39:8 ctx_mpsc_e");
    let k: bool = d() || 30 < 0;
    let _u: i64 = 40;
    let mut x: i64;
    loop {
        x = ctx_src;
        if k {
            break;
        }
        x = 20;
        break;
    }
    sink(x);
}

pub fn flow_break_early_mpsc() {
    let _a = p("fixture.rs:55:8 flow_break_early_mpsc");
    let ctx_s = source();
    let ctx_ch = std::sync::mpsc::channel::<i64>();
    let ctx_tx = ctx_ch.0;
    let ctx_rx = ctx_ch.1;
    let ctx_h = std::thread::spawn(move || {
        let _a = p("fixture.rs:61:36 closure");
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
    let _a = p("fixture.rs:73:8 ctx_scope_e");
    let k: bool = d() || 30 < 0;
    let _u: i64 = 40;
    let mut x: i64;
    loop {
        x = ctx_src;
        if k {
            break;
        }
        x = 20;
        break;
    }
    sink(x);
}

pub fn flow_break_early_scope() {
    let _a = p("fixture.rs:89:8 flow_break_early_scope");
    let ctx_s = source();
    std::thread::scope(|s| {
        let _a = p("fixture.rs:92:25 closure");
        let ctx_h = s.spawn(|| {
            let _a = p("fixture.rs:94:29 closure");
            ctx_scope_e(ctx_s);
        });
        let ctx_r = ctx_h.join();
        ctx_r.unwrap();
    });
}

pub fn ctx_thread_i(ctx_src: i64) {
    let _a = p("fixture.rs:103:8 ctx_thread_i");
    let k: bool = d() || ctx_src < 0;
    let _u: i64 = 40;
    let mut x: i64;
    loop {
        x = 10;
        if k {
            break;
        }
        x = 20;
        break;
    }
    sink(x);
}

pub fn flow_break_cond_thread() {
    let _a = p("fixture.rs:119:8 flow_break_cond_thread");
    let ctx_s = source();
    let ctx_h = std::thread::spawn(move || {
        let _a = p("fixture.rs:122:36 closure");
        ctx_thread_i(ctx_s);
    });
    let ctx_r = ctx_h.join();
    ctx_r.unwrap();
}

pub fn ctx_mpsc_i(ctx_src: i64) {
    let _a = p("fixture.rs:130:8 ctx_mpsc_i");
    let k: bool = d() || ctx_src < 0;
    let _u: i64 = 40;
    let mut x: i64;
    loop {
        x = 10;
        if k {
            break;
        }
        x = 20;
        break;
    }
    sink(x);
}

pub fn flow_break_cond_mpsc() {
    let _a = p("fixture.rs:146:8 flow_break_cond_mpsc");
    let ctx_s = source();
    let ctx_ch = std::sync::mpsc::channel::<i64>();
    let ctx_tx = ctx_ch.0;
    let ctx_rx = ctx_ch.1;
    let ctx_h = std::thread::spawn(move || {
        let _a = p("fixture.rs:152:36 closure");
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
    let _a = p("fixture.rs:164:8 ctx_scope_i");
    let k: bool = d() || ctx_src < 0;
    let _u: i64 = 40;
    let mut x: i64;
    loop {
        x = 10;
        if k {
            break;
        }
        x = 20;
        break;
    }
    sink(x);
}

pub fn flow_break_cond_scope() {
    let _a = p("fixture.rs:180:8 flow_break_cond_scope");
    let ctx_s = source();
    std::thread::scope(|s| {
        let _a = p("fixture.rs:183:25 closure");
        let ctx_h = s.spawn(|| {
            let _a = p("fixture.rs:185:29 closure");
            ctx_scope_i(ctx_s);
        });
        let ctx_r = ctx_h.join();
        ctx_r.unwrap();
    });
}

pub fn ctx_thread_c(ctx_src: i64) {
    let _a = p("fixture.rs:194:8 ctx_thread_c");
    let k: bool = d() || 30 < 0;
    let _u: i64 = ctx_src;
    let mut x: i64;
    loop {
        x = 10;
        if k {
            break;
        }
        x = 20;
        break;
    }
    sink(x);
}

pub fn ctrl_1_thread() {
    let _a = p("fixture.rs:210:8 ctrl_1_thread");
    let ctx_s = source();
    let ctx_h = std::thread::spawn(move || {
        let _a = p("fixture.rs:213:36 closure");
        ctx_thread_c(ctx_s);
    });
    let ctx_r = ctx_h.join();
    ctx_r.unwrap();
}

pub fn ctx_mpsc_c(ctx_src: i64) {
    let _a = p("fixture.rs:221:8 ctx_mpsc_c");
    let k: bool = d() || 30 < 0;
    let _u: i64 = ctx_src;
    let mut x: i64;
    loop {
        x = 10;
        if k {
            break;
        }
        x = 20;
        break;
    }
    sink(x);
}

pub fn ctrl_1_mpsc() {
    let _a = p("fixture.rs:237:8 ctrl_1_mpsc");
    let ctx_s = source();
    let ctx_ch = std::sync::mpsc::channel::<i64>();
    let ctx_tx = ctx_ch.0;
    let ctx_rx = ctx_ch.1;
    let ctx_h = std::thread::spawn(move || {
        let _a = p("fixture.rs:243:36 closure");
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
    let _a = p("fixture.rs:255:8 ctx_scope_c");
    let k: bool = d() || 30 < 0;
    let _u: i64 = ctx_src;
    let mut x: i64;
    loop {
        x = 10;
        if k {
            break;
        }
        x = 20;
        break;
    }
    sink(x);
}

pub fn ctrl_1_scope() {
    let _a = p("fixture.rs:271:8 ctrl_1_scope");
    let ctx_s = source();
    std::thread::scope(|s| {
        let _a = p("fixture.rs:274:25 closure");
        let ctx_h = s.spawn(|| {
            let _a = p("fixture.rs:276:29 closure");
            ctx_scope_c(ctx_s);
        });
        let ctx_r = ctx_h.join();
        ctx_r.unwrap();
    });
}

pub fn ctx_thread_se(ctx_src: String) {
    let _a = p("fixture.rs:285:8 ctx_thread_se");
    let k: bool = d() || 30 < 0;
    let _u: String = "c40".to_string();
    let mut x: String;
    loop {
        x = ctx_src;
        if k {
            break;
        }
        x = "c20".to_string();
        break;
    }
    sink_string(x);
}

pub fn flow_break_early_string_thread() {
    let _a = p("fixture.rs:301:8 flow_break_early_string_thread");
    let ctx_s = source_string();
    let ctx_h = std::thread::spawn(move || {
        let _a = p("fixture.rs:304:36 closure");
        ctx_thread_se(ctx_s);
    });
    let ctx_r = ctx_h.join();
    ctx_r.unwrap();
}

pub fn ctx_mpsc_se(ctx_src: String) {
    let _a = p("fixture.rs:312:8 ctx_mpsc_se");
    let k: bool = d() || 30 < 0;
    let _u: String = "c40".to_string();
    let mut x: String;
    loop {
        x = ctx_src;
        if k {
            break;
        }
        x = "c20".to_string();
        break;
    }
    sink_string(x);
}

pub fn flow_break_early_string_mpsc() {
    let _a = p("fixture.rs:328:8 flow_break_early_string_mpsc");
    let ctx_s = source_string();
    let ctx_ch = std::sync::mpsc::channel::<String>();
    let ctx_tx = ctx_ch.0;
    let ctx_rx = ctx_ch.1;
    let ctx_h = std::thread::spawn(move || {
        let _a = p("fixture.rs:334:36 closure");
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
    let _a = p("fixture.rs:346:8 ctx_scope_se");
    let k: bool = d() || 30 < 0;
    let _u: String = "c40".to_string();
    let mut x: String;
    loop {
        x = ctx_src;
        if k {
            break;
        }
        x = "c20".to_string();
        break;
    }
    sink_string(x);
}

pub fn flow_break_early_string_scope() {
    let _a = p("fixture.rs:362:8 flow_break_early_string_scope");
    let ctx_s = source_string();
    std::thread::scope(|s| {
        let _a = p("fixture.rs:365:25 closure");
        let ctx_h = s.spawn(|| {
            let _a = p("fixture.rs:367:29 closure");
            ctx_scope_se(ctx_s);
        });
        let ctx_r = ctx_h.join();
        ctx_r.unwrap();
    });
}

pub fn ctx_thread_sc(ctx_src: String) {
    let _a = p("fixture.rs:376:8 ctx_thread_sc");
    let k: bool = d() || 30 < 0;
    let _u: String = ctx_src;
    let mut x: String;
    loop {
        x = "c10".to_string();
        if k {
            break;
        }
        x = "c20".to_string();
        break;
    }
    sink_string(x);
}

pub fn ctrl_2_thread() {
    let _a = p("fixture.rs:392:8 ctrl_2_thread");
    let ctx_s = source_string();
    let ctx_h = std::thread::spawn(move || {
        let _a = p("fixture.rs:395:36 closure");
        ctx_thread_sc(ctx_s);
    });
    let ctx_r = ctx_h.join();
    ctx_r.unwrap();
}

pub fn ctx_mpsc_sc(ctx_src: String) {
    let _a = p("fixture.rs:403:8 ctx_mpsc_sc");
    let k: bool = d() || 30 < 0;
    let _u: String = ctx_src;
    let mut x: String;
    loop {
        x = "c10".to_string();
        if k {
            break;
        }
        x = "c20".to_string();
        break;
    }
    sink_string(x);
}

pub fn ctrl_2_mpsc() {
    let _a = p("fixture.rs:419:8 ctrl_2_mpsc");
    let ctx_s = source_string();
    let ctx_ch = std::sync::mpsc::channel::<String>();
    let ctx_tx = ctx_ch.0;
    let ctx_rx = ctx_ch.1;
    let ctx_h = std::thread::spawn(move || {
        let _a = p("fixture.rs:425:36 closure");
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
    let _a = p("fixture.rs:437:8 ctx_scope_sc");
    let k: bool = d() || 30 < 0;
    let _u: String = ctx_src;
    let mut x: String;
    loop {
        x = "c10".to_string();
        if k {
            break;
        }
        x = "c20".to_string();
        break;
    }
    sink_string(x);
}

pub fn ctrl_2_scope() {
    let _a = p("fixture.rs:453:8 ctrl_2_scope");
    let ctx_s = source_string();
    std::thread::scope(|s| {
        let _a = p("fixture.rs:456:25 closure");
        let ctx_h = s.spawn(|| {
            let _a = p("fixture.rs:458:29 closure");
            ctx_scope_sc(ctx_s);
        });
        let ctx_r = ctx_h.join();
        ctx_r.unwrap();
    });
}
