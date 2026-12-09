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
    macro_rules! which {
        ($e:expr) => { -5 };
    }
    let first = which!(y);
    macro_rules! which {
        ($e:expr) => { $e };
    }
    let second = which!(x);
    sink(first + &second);
}

pub fn flow_later_definition_thread() {
    let _a = p("fixture.rs:27:8 flow_later_definition_thread");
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
    let x: i64 = ctx_src;
    let y: i64 = 20;
    macro_rules! which {
        ($e:expr) => { -5 };
    }
    let first = which!(y);
    macro_rules! which {
        ($e:expr) => { $e };
    }
    let second = which!(x);
    sink(first + &second);
}

pub fn flow_later_definition_mpsc() {
    let _a = p("fixture.rs:53:8 flow_later_definition_mpsc");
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
    let x: i64 = ctx_src;
    let y: i64 = 20;
    macro_rules! which {
        ($e:expr) => { -5 };
    }
    let first = which!(y);
    macro_rules! which {
        ($e:expr) => { $e };
    }
    let second = which!(x);
    sink(first + &second);
}

pub fn flow_later_definition_scope() {
    let _a = p("fixture.rs:86:8 flow_later_definition_scope");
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
    let x: i64 = 10;
    let y: i64 = ctx_src;
    macro_rules! which {
        ($e:expr) => { -5 };
    }
    let first = which!(y);
    macro_rules! which {
        ($e:expr) => { $e };
    }
    let second = which!(x);
    sink(first + &second);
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
    let x: i64 = 10;
    let y: i64 = ctx_src;
    macro_rules! which {
        ($e:expr) => { -5 };
    }
    let first = which!(y);
    macro_rules! which {
        ($e:expr) => { $e };
    }
    let second = which!(x);
    sink(first + &second);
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
    let x: i64 = 10;
    let y: i64 = ctx_src;
    macro_rules! which {
        ($e:expr) => { -5 };
    }
    let first = which!(y);
    macro_rules! which {
        ($e:expr) => { $e };
    }
    let second = which!(x);
    sink(first + &second);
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
    let x: String = ctx_src;
    let y: String = "c20".to_string();
    macro_rules! which {
        ($e:expr) => { "mark".to_string() };
    }
    let first = which!(y);
    macro_rules! which {
        ($e:expr) => { $e };
    }
    let second = which!(x);
    sink_string(first + &second);
}

pub fn flow_later_definition_string_thread() {
    let _a = p("fixture.rs:203:8 flow_later_definition_string_thread");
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
    let x: String = ctx_src;
    let y: String = "c20".to_string();
    macro_rules! which {
        ($e:expr) => { "mark".to_string() };
    }
    let first = which!(y);
    macro_rules! which {
        ($e:expr) => { $e };
    }
    let second = which!(x);
    sink_string(first + &second);
}

pub fn flow_later_definition_string_mpsc() {
    let _a = p("fixture.rs:229:8 flow_later_definition_string_mpsc");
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
    let x: String = ctx_src;
    let y: String = "c20".to_string();
    macro_rules! which {
        ($e:expr) => { "mark".to_string() };
    }
    let first = which!(y);
    macro_rules! which {
        ($e:expr) => { $e };
    }
    let second = which!(x);
    sink_string(first + &second);
}

pub fn flow_later_definition_string_scope() {
    let _a = p("fixture.rs:262:8 flow_later_definition_string_scope");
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
    let x: String = "c10".to_string();
    let y: String = ctx_src;
    macro_rules! which {
        ($e:expr) => { "mark".to_string() };
    }
    let first = which!(y);
    macro_rules! which {
        ($e:expr) => { $e };
    }
    let second = which!(x);
    sink_string(first + &second);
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
    let x: String = "c10".to_string();
    let y: String = ctx_src;
    macro_rules! which {
        ($e:expr) => { "mark".to_string() };
    }
    let first = which!(y);
    macro_rules! which {
        ($e:expr) => { $e };
    }
    let second = which!(x);
    sink_string(first + &second);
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
    let x: String = "c10".to_string();
    let y: String = ctx_src;
    macro_rules! which {
        ($e:expr) => { "mark".to_string() };
    }
    let first = which!(y);
    macro_rules! which {
        ($e:expr) => { $e };
    }
    let second = which!(x);
    sink_string(first + &second);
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
