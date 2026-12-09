use crate::rt::{p, t};

pub fn fixture() {
    let _a = p("fixture.rs:3:8 fixture");
    t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{d, sink, sink_string, source, source_string};

pub fn ctx_thread_e(ctx_src: i64) {
    let _a = p("fixture.rs:12:8 ctx_thread_e");
    let a1: i64 = ctx_src;
    let b1: i64 = 20;
    let mut o1: Option<i64> = if d() {
        Some(a1)
    } else {
        None
    };
    let o2: Option<i64> = if d() {
        Some(b1)
    } else {
        None
    };
    let mut x: i64 = 30;
    let _u: i64 = 40;
    while let Some(a) = o1 && let Some(b) = &o2 {
        x = a + b;
        o1 = None;
    }
    sink(x);
}

pub fn flow_chain_first_thread() {
    let _a = p("fixture.rs:35:8 flow_chain_first_thread");
    let ctx_s = source();
    let ctx_h = std::thread::spawn(move || {
        let _a = p("fixture.rs:38:36 closure");
        ctx_thread_e(ctx_s);
    });
    let ctx_r = ctx_h.join();
    ctx_r.unwrap();
}

pub fn ctx_mpsc_e(ctx_src: i64) {
    let _a = p("fixture.rs:46:8 ctx_mpsc_e");
    let a1: i64 = ctx_src;
    let b1: i64 = 20;
    let mut o1: Option<i64> = if d() {
        Some(a1)
    } else {
        None
    };
    let o2: Option<i64> = if d() {
        Some(b1)
    } else {
        None
    };
    let mut x: i64 = 30;
    let _u: i64 = 40;
    while let Some(a) = o1 && let Some(b) = &o2 {
        x = a + b;
        o1 = None;
    }
    sink(x);
}

pub fn flow_chain_first_mpsc() {
    let _a = p("fixture.rs:69:8 flow_chain_first_mpsc");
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

pub fn ctx_scope_e(ctx_src: i64) {
    let _a = p("fixture.rs:87:8 ctx_scope_e");
    let a1: i64 = ctx_src;
    let b1: i64 = 20;
    let mut o1: Option<i64> = if d() {
        Some(a1)
    } else {
        None
    };
    let o2: Option<i64> = if d() {
        Some(b1)
    } else {
        None
    };
    let mut x: i64 = 30;
    let _u: i64 = 40;
    while let Some(a) = o1 && let Some(b) = &o2 {
        x = a + b;
        o1 = None;
    }
    sink(x);
}

pub fn flow_chain_first_scope() {
    let _a = p("fixture.rs:110:8 flow_chain_first_scope");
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

pub fn ctx_thread_c(ctx_src: i64) {
    let _a = p("fixture.rs:124:8 ctx_thread_c");
    let a1: i64 = 10;
    let b1: i64 = 20;
    let mut o1: Option<i64> = if d() {
        Some(a1)
    } else {
        None
    };
    let o2: Option<i64> = if d() {
        Some(b1)
    } else {
        None
    };
    let mut x: i64 = 30;
    let _u: i64 = ctx_src;
    while let Some(a) = o1 && let Some(b) = &o2 {
        x = a + b;
        o1 = None;
    }
    sink(x);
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

pub fn ctx_mpsc_c(ctx_src: i64) {
    let _a = p("fixture.rs:158:8 ctx_mpsc_c");
    let a1: i64 = 10;
    let b1: i64 = 20;
    let mut o1: Option<i64> = if d() {
        Some(a1)
    } else {
        None
    };
    let o2: Option<i64> = if d() {
        Some(b1)
    } else {
        None
    };
    let mut x: i64 = 30;
    let _u: i64 = ctx_src;
    while let Some(a) = o1 && let Some(b) = &o2 {
        x = a + b;
        o1 = None;
    }
    sink(x);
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

pub fn ctx_scope_c(ctx_src: i64) {
    let _a = p("fixture.rs:199:8 ctx_scope_c");
    let a1: i64 = 10;
    let b1: i64 = 20;
    let mut o1: Option<i64> = if d() {
        Some(a1)
    } else {
        None
    };
    let o2: Option<i64> = if d() {
        Some(b1)
    } else {
        None
    };
    let mut x: i64 = 30;
    let _u: i64 = ctx_src;
    while let Some(a) = o1 && let Some(b) = &o2 {
        x = a + b;
        o1 = None;
    }
    sink(x);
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

pub fn ctx_thread_se(ctx_src: String) {
    let _a = p("fixture.rs:236:8 ctx_thread_se");
    let a1: String = ctx_src;
    let b1: String = "c20".to_string();
    let mut o1: Option<String> = if d() {
        Some(a1)
    } else {
        None
    };
    let o2: Option<String> = if d() {
        Some(b1)
    } else {
        None
    };
    let mut x: String = "c30".to_string();
    let _u: String = "c40".to_string();
    while let Some(a) = o1 && let Some(b) = &o2 {
        x = a + b;
        o1 = None;
    }
    sink_string(x);
}

pub fn flow_chain_first_string_thread() {
    let _a = p("fixture.rs:259:8 flow_chain_first_string_thread");
    let ctx_s = source_string();
    let ctx_h = std::thread::spawn(move || {
        let _a = p("fixture.rs:262:36 closure");
        ctx_thread_se(ctx_s);
    });
    let ctx_r = ctx_h.join();
    ctx_r.unwrap();
}

pub fn ctx_mpsc_se(ctx_src: String) {
    let _a = p("fixture.rs:270:8 ctx_mpsc_se");
    let a1: String = ctx_src;
    let b1: String = "c20".to_string();
    let mut o1: Option<String> = if d() {
        Some(a1)
    } else {
        None
    };
    let o2: Option<String> = if d() {
        Some(b1)
    } else {
        None
    };
    let mut x: String = "c30".to_string();
    let _u: String = "c40".to_string();
    while let Some(a) = o1 && let Some(b) = &o2 {
        x = a + b;
        o1 = None;
    }
    sink_string(x);
}

pub fn flow_chain_first_string_mpsc() {
    let _a = p("fixture.rs:293:8 flow_chain_first_string_mpsc");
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

pub fn ctx_scope_se(ctx_src: String) {
    let _a = p("fixture.rs:311:8 ctx_scope_se");
    let a1: String = ctx_src;
    let b1: String = "c20".to_string();
    let mut o1: Option<String> = if d() {
        Some(a1)
    } else {
        None
    };
    let o2: Option<String> = if d() {
        Some(b1)
    } else {
        None
    };
    let mut x: String = "c30".to_string();
    let _u: String = "c40".to_string();
    while let Some(a) = o1 && let Some(b) = &o2 {
        x = a + b;
        o1 = None;
    }
    sink_string(x);
}

pub fn flow_chain_first_string_scope() {
    let _a = p("fixture.rs:334:8 flow_chain_first_string_scope");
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

pub fn ctx_thread_sc(ctx_src: String) {
    let _a = p("fixture.rs:348:8 ctx_thread_sc");
    let a1: String = "c10".to_string();
    let b1: String = "c20".to_string();
    let mut o1: Option<String> = if d() {
        Some(a1)
    } else {
        None
    };
    let o2: Option<String> = if d() {
        Some(b1)
    } else {
        None
    };
    let mut x: String = "c30".to_string();
    let _u: String = ctx_src;
    while let Some(a) = o1 && let Some(b) = &o2 {
        x = a + b;
        o1 = None;
    }
    sink_string(x);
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

pub fn ctx_mpsc_sc(ctx_src: String) {
    let _a = p("fixture.rs:382:8 ctx_mpsc_sc");
    let a1: String = "c10".to_string();
    let b1: String = "c20".to_string();
    let mut o1: Option<String> = if d() {
        Some(a1)
    } else {
        None
    };
    let o2: Option<String> = if d() {
        Some(b1)
    } else {
        None
    };
    let mut x: String = "c30".to_string();
    let _u: String = ctx_src;
    while let Some(a) = o1 && let Some(b) = &o2 {
        x = a + b;
        o1 = None;
    }
    sink_string(x);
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

pub fn ctx_scope_sc(ctx_src: String) {
    let _a = p("fixture.rs:423:8 ctx_scope_sc");
    let a1: String = "c10".to_string();
    let b1: String = "c20".to_string();
    let mut o1: Option<String> = if d() {
        Some(a1)
    } else {
        None
    };
    let o2: Option<String> = if d() {
        Some(b1)
    } else {
        None
    };
    let mut x: String = "c30".to_string();
    let _u: String = ctx_src;
    while let Some(a) = o1 && let Some(b) = &o2 {
        x = a + b;
        o1 = None;
    }
    sink_string(x);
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
