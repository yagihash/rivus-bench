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
    let o1: Option<i64> = if d() {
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
    if let Some(a) = o1 && let Some(b) = o2 {
        x = a + &b;
    }
    sink(x);
}

pub fn flow_chain_first_thread() {
    let _a = p("fixture.rs:34:8 flow_chain_first_thread");
    let ctx_s = source();
    let ctx_h = std::thread::spawn(move || {
        let _a = p("fixture.rs:37:36 closure");
        ctx_thread_e(ctx_s);
    });
    let ctx_r = ctx_h.join();
    ctx_r.unwrap();
}

pub fn ctx_mpsc_e(ctx_src: i64) {
    let _a = p("fixture.rs:45:8 ctx_mpsc_e");
    let a1: i64 = ctx_src;
    let b1: i64 = 20;
    let o1: Option<i64> = if d() {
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
    if let Some(a) = o1 && let Some(b) = o2 {
        x = a + &b;
    }
    sink(x);
}

pub fn flow_chain_first_mpsc() {
    let _a = p("fixture.rs:67:8 flow_chain_first_mpsc");
    let ctx_s = source();
    let ctx_ch = std::sync::mpsc::channel::<i64>();
    let ctx_tx = ctx_ch.0;
    let ctx_rx = ctx_ch.1;
    let ctx_h = std::thread::spawn(move || {
        let _a = p("fixture.rs:73:36 closure");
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
    let _a = p("fixture.rs:85:8 ctx_scope_e");
    let a1: i64 = ctx_src;
    let b1: i64 = 20;
    let o1: Option<i64> = if d() {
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
    if let Some(a) = o1 && let Some(b) = o2 {
        x = a + &b;
    }
    sink(x);
}

pub fn flow_chain_first_scope() {
    let _a = p("fixture.rs:107:8 flow_chain_first_scope");
    let ctx_s = source();
    std::thread::scope(|s| {
        let _a = p("fixture.rs:110:25 closure");
        let ctx_h = s.spawn(|| {
            let _a = p("fixture.rs:112:29 closure");
            ctx_scope_e(ctx_s);
        });
        let ctx_r = ctx_h.join();
        ctx_r.unwrap();
    });
}

pub fn ctx_thread_c(ctx_src: i64) {
    let _a = p("fixture.rs:121:8 ctx_thread_c");
    let a1: i64 = 10;
    let b1: i64 = 20;
    let o1: Option<i64> = if d() {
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
    if let Some(a) = o1 && let Some(b) = o2 {
        x = a + &b;
    }
    sink(x);
}

pub fn ctrl_1_thread() {
    let _a = p("fixture.rs:143:8 ctrl_1_thread");
    let ctx_s = source();
    let ctx_h = std::thread::spawn(move || {
        let _a = p("fixture.rs:146:36 closure");
        ctx_thread_c(ctx_s);
    });
    let ctx_r = ctx_h.join();
    ctx_r.unwrap();
}

pub fn ctx_mpsc_c(ctx_src: i64) {
    let _a = p("fixture.rs:154:8 ctx_mpsc_c");
    let a1: i64 = 10;
    let b1: i64 = 20;
    let o1: Option<i64> = if d() {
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
    if let Some(a) = o1 && let Some(b) = o2 {
        x = a + &b;
    }
    sink(x);
}

pub fn ctrl_1_mpsc() {
    let _a = p("fixture.rs:176:8 ctrl_1_mpsc");
    let ctx_s = source();
    let ctx_ch = std::sync::mpsc::channel::<i64>();
    let ctx_tx = ctx_ch.0;
    let ctx_rx = ctx_ch.1;
    let ctx_h = std::thread::spawn(move || {
        let _a = p("fixture.rs:182:36 closure");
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
    let _a = p("fixture.rs:194:8 ctx_scope_c");
    let a1: i64 = 10;
    let b1: i64 = 20;
    let o1: Option<i64> = if d() {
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
    if let Some(a) = o1 && let Some(b) = o2 {
        x = a + &b;
    }
    sink(x);
}

pub fn ctrl_1_scope() {
    let _a = p("fixture.rs:216:8 ctrl_1_scope");
    let ctx_s = source();
    std::thread::scope(|s| {
        let _a = p("fixture.rs:219:25 closure");
        let ctx_h = s.spawn(|| {
            let _a = p("fixture.rs:221:29 closure");
            ctx_scope_c(ctx_s);
        });
        let ctx_r = ctx_h.join();
        ctx_r.unwrap();
    });
}

pub fn ctx_thread_se(ctx_src: String) {
    let _a = p("fixture.rs:230:8 ctx_thread_se");
    let a1: String = ctx_src;
    let b1: String = "c20".to_string();
    let o1: Option<String> = if d() {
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
    if let Some(a) = o1 && let Some(b) = o2 {
        x = a + &b;
    }
    sink_string(x);
}

pub fn flow_chain_first_string_thread() {
    let _a = p("fixture.rs:252:8 flow_chain_first_string_thread");
    let ctx_s = source_string();
    let ctx_h = std::thread::spawn(move || {
        let _a = p("fixture.rs:255:36 closure");
        ctx_thread_se(ctx_s);
    });
    let ctx_r = ctx_h.join();
    ctx_r.unwrap();
}

pub fn ctx_mpsc_se(ctx_src: String) {
    let _a = p("fixture.rs:263:8 ctx_mpsc_se");
    let a1: String = ctx_src;
    let b1: String = "c20".to_string();
    let o1: Option<String> = if d() {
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
    if let Some(a) = o1 && let Some(b) = o2 {
        x = a + &b;
    }
    sink_string(x);
}

pub fn flow_chain_first_string_mpsc() {
    let _a = p("fixture.rs:285:8 flow_chain_first_string_mpsc");
    let ctx_s = source_string();
    let ctx_ch = std::sync::mpsc::channel::<String>();
    let ctx_tx = ctx_ch.0;
    let ctx_rx = ctx_ch.1;
    let ctx_h = std::thread::spawn(move || {
        let _a = p("fixture.rs:291:36 closure");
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
    let _a = p("fixture.rs:303:8 ctx_scope_se");
    let a1: String = ctx_src;
    let b1: String = "c20".to_string();
    let o1: Option<String> = if d() {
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
    if let Some(a) = o1 && let Some(b) = o2 {
        x = a + &b;
    }
    sink_string(x);
}

pub fn flow_chain_first_string_scope() {
    let _a = p("fixture.rs:325:8 flow_chain_first_string_scope");
    let ctx_s = source_string();
    std::thread::scope(|s| {
        let _a = p("fixture.rs:328:25 closure");
        let ctx_h = s.spawn(|| {
            let _a = p("fixture.rs:330:29 closure");
            ctx_scope_se(ctx_s);
        });
        let ctx_r = ctx_h.join();
        ctx_r.unwrap();
    });
}

pub fn ctx_thread_sc(ctx_src: String) {
    let _a = p("fixture.rs:339:8 ctx_thread_sc");
    let a1: String = "c10".to_string();
    let b1: String = "c20".to_string();
    let o1: Option<String> = if d() {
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
    if let Some(a) = o1 && let Some(b) = o2 {
        x = a + &b;
    }
    sink_string(x);
}

pub fn ctrl_2_thread() {
    let _a = p("fixture.rs:361:8 ctrl_2_thread");
    let ctx_s = source_string();
    let ctx_h = std::thread::spawn(move || {
        let _a = p("fixture.rs:364:36 closure");
        ctx_thread_sc(ctx_s);
    });
    let ctx_r = ctx_h.join();
    ctx_r.unwrap();
}

pub fn ctx_mpsc_sc(ctx_src: String) {
    let _a = p("fixture.rs:372:8 ctx_mpsc_sc");
    let a1: String = "c10".to_string();
    let b1: String = "c20".to_string();
    let o1: Option<String> = if d() {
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
    if let Some(a) = o1 && let Some(b) = o2 {
        x = a + &b;
    }
    sink_string(x);
}

pub fn ctrl_2_mpsc() {
    let _a = p("fixture.rs:394:8 ctrl_2_mpsc");
    let ctx_s = source_string();
    let ctx_ch = std::sync::mpsc::channel::<String>();
    let ctx_tx = ctx_ch.0;
    let ctx_rx = ctx_ch.1;
    let ctx_h = std::thread::spawn(move || {
        let _a = p("fixture.rs:400:36 closure");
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
    let _a = p("fixture.rs:412:8 ctx_scope_sc");
    let a1: String = "c10".to_string();
    let b1: String = "c20".to_string();
    let o1: Option<String> = if d() {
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
    if let Some(a) = o1 && let Some(b) = o2 {
        x = a + &b;
    }
    sink_string(x);
}

pub fn ctrl_2_scope() {
    let _a = p("fixture.rs:434:8 ctrl_2_scope");
    let ctx_s = source_string();
    std::thread::scope(|s| {
        let _a = p("fixture.rs:437:25 closure");
        let ctx_h = s.spawn(|| {
            let _a = p("fixture.rs:439:29 closure");
            ctx_scope_sc(ctx_s);
        });
        let ctx_r = ctx_h.join();
        ctx_r.unwrap();
    });
}
