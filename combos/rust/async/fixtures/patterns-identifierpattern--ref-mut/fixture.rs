use crate::rt::{p, t};

pub fn fixture() {
    let _a = p("fixture.rs:3:8 fixture");
    t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{d, sink, sink_string, source, source_string};

pub fn ctx_thread_e(ctx_src: i64) {
    let _a = p("fixture.rs:12:8 ctx_thread_e");
    let b: i64 = 20;
    let mut o: Option<i64> = if d() {
        Some(b)
    } else {
        None
    };
    match o {
        Some(ref mut v) => {
            *v = ctx_src;
        }
        None => {}
    }
    let x: i64 = match o {
        Some(w) => w,
        None => 30,
    };
    sink(x);
}

pub fn flow_mut_write_thread() {
    let _a = p("fixture.rs:33:8 flow_mut_write_thread");
    let ctx_s = source();
    let ctx_h = std::thread::spawn(move || {
        let _a = p("fixture.rs:36:36 closure");
        ctx_thread_e(ctx_s);
    });
    let ctx_r = ctx_h.join();
    ctx_r.unwrap();
}

pub fn ctx_mpsc_e(ctx_src: i64) {
    let _a = p("fixture.rs:44:8 ctx_mpsc_e");
    let b: i64 = 20;
    let mut o: Option<i64> = if d() {
        Some(b)
    } else {
        None
    };
    match o {
        Some(ref mut v) => {
            *v = ctx_src;
        }
        None => {}
    }
    let x: i64 = match o {
        Some(w) => w,
        None => 30,
    };
    sink(x);
}

pub fn flow_mut_write_mpsc() {
    let _a = p("fixture.rs:65:8 flow_mut_write_mpsc");
    let ctx_s = source();
    let ctx_ch = std::sync::mpsc::channel::<i64>();
    let ctx_tx = ctx_ch.0;
    let ctx_rx = ctx_ch.1;
    let ctx_h = std::thread::spawn(move || {
        let _a = p("fixture.rs:71:36 closure");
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
    let _a = p("fixture.rs:83:8 ctx_scope_e");
    let b: i64 = 20;
    let mut o: Option<i64> = if d() {
        Some(b)
    } else {
        None
    };
    match o {
        Some(ref mut v) => {
            *v = ctx_src;
        }
        None => {}
    }
    let x: i64 = match o {
        Some(w) => w,
        None => 30,
    };
    sink(x);
}

pub fn flow_mut_write_scope() {
    let _a = p("fixture.rs:104:8 flow_mut_write_scope");
    let ctx_s = source();
    std::thread::scope(|s| {
        let _a = p("fixture.rs:107:25 closure");
        let ctx_h = s.spawn(|| {
            let _a = p("fixture.rs:109:29 closure");
            ctx_scope_e(ctx_s);
        });
        let ctx_r = ctx_h.join();
        ctx_r.unwrap();
    });
}

pub fn ctx_thread_c(ctx_src: i64) {
    let _a = p("fixture.rs:118:8 ctx_thread_c");
    let b: i64 = ctx_src;
    let mut o: Option<i64> = if d() {
        Some(b)
    } else {
        None
    };
    match o {
        Some(ref mut v) => {
            *v = 10;
        }
        None => {}
    }
    let x: i64 = match o {
        Some(w) => w,
        None => 30,
    };
    sink(x);
}

pub fn ctrl_1_thread() {
    let _a = p("fixture.rs:139:8 ctrl_1_thread");
    let ctx_s = source();
    let ctx_h = std::thread::spawn(move || {
        let _a = p("fixture.rs:142:36 closure");
        ctx_thread_c(ctx_s);
    });
    let ctx_r = ctx_h.join();
    ctx_r.unwrap();
}

pub fn ctx_mpsc_c(ctx_src: i64) {
    let _a = p("fixture.rs:150:8 ctx_mpsc_c");
    let b: i64 = ctx_src;
    let mut o: Option<i64> = if d() {
        Some(b)
    } else {
        None
    };
    match o {
        Some(ref mut v) => {
            *v = 10;
        }
        None => {}
    }
    let x: i64 = match o {
        Some(w) => w,
        None => 30,
    };
    sink(x);
}

pub fn ctrl_1_mpsc() {
    let _a = p("fixture.rs:171:8 ctrl_1_mpsc");
    let ctx_s = source();
    let ctx_ch = std::sync::mpsc::channel::<i64>();
    let ctx_tx = ctx_ch.0;
    let ctx_rx = ctx_ch.1;
    let ctx_h = std::thread::spawn(move || {
        let _a = p("fixture.rs:177:36 closure");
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
    let _a = p("fixture.rs:189:8 ctx_scope_c");
    let b: i64 = ctx_src;
    let mut o: Option<i64> = if d() {
        Some(b)
    } else {
        None
    };
    match o {
        Some(ref mut v) => {
            *v = 10;
        }
        None => {}
    }
    let x: i64 = match o {
        Some(w) => w,
        None => 30,
    };
    sink(x);
}

pub fn ctrl_1_scope() {
    let _a = p("fixture.rs:210:8 ctrl_1_scope");
    let ctx_s = source();
    std::thread::scope(|s| {
        let _a = p("fixture.rs:213:25 closure");
        let ctx_h = s.spawn(|| {
            let _a = p("fixture.rs:215:29 closure");
            ctx_scope_c(ctx_s);
        });
        let ctx_r = ctx_h.join();
        ctx_r.unwrap();
    });
}

pub fn ctx_thread_se(ctx_src: String) {
    let _a = p("fixture.rs:224:8 ctx_thread_se");
    let b: String = "c20".to_string();
    let mut o: Option<String> = if d() {
        Some(b)
    } else {
        None
    };
    match o {
        Some(ref mut v) => {
            *v = ctx_src;
        }
        None => {}
    }
    let x: String = match o {
        Some(w) => w,
        None => "c30".to_string(),
    };
    sink_string(x);
}

pub fn flow_mut_write_string_thread() {
    let _a = p("fixture.rs:245:8 flow_mut_write_string_thread");
    let ctx_s = source_string();
    let ctx_h = std::thread::spawn(move || {
        let _a = p("fixture.rs:248:36 closure");
        ctx_thread_se(ctx_s);
    });
    let ctx_r = ctx_h.join();
    ctx_r.unwrap();
}

pub fn ctx_mpsc_se(ctx_src: String) {
    let _a = p("fixture.rs:256:8 ctx_mpsc_se");
    let b: String = "c20".to_string();
    let mut o: Option<String> = if d() {
        Some(b)
    } else {
        None
    };
    match o {
        Some(ref mut v) => {
            *v = ctx_src;
        }
        None => {}
    }
    let x: String = match o {
        Some(w) => w,
        None => "c30".to_string(),
    };
    sink_string(x);
}

pub fn flow_mut_write_string_mpsc() {
    let _a = p("fixture.rs:277:8 flow_mut_write_string_mpsc");
    let ctx_s = source_string();
    let ctx_ch = std::sync::mpsc::channel::<String>();
    let ctx_tx = ctx_ch.0;
    let ctx_rx = ctx_ch.1;
    let ctx_h = std::thread::spawn(move || {
        let _a = p("fixture.rs:283:36 closure");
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
    let _a = p("fixture.rs:295:8 ctx_scope_se");
    let b: String = "c20".to_string();
    let mut o: Option<String> = if d() {
        Some(b)
    } else {
        None
    };
    match o {
        Some(ref mut v) => {
            *v = ctx_src;
        }
        None => {}
    }
    let x: String = match o {
        Some(w) => w,
        None => "c30".to_string(),
    };
    sink_string(x);
}

pub fn flow_mut_write_string_scope() {
    let _a = p("fixture.rs:316:8 flow_mut_write_string_scope");
    let ctx_s = source_string();
    std::thread::scope(|s| {
        let _a = p("fixture.rs:319:25 closure");
        let ctx_h = s.spawn(|| {
            let _a = p("fixture.rs:321:29 closure");
            ctx_scope_se(ctx_s);
        });
        let ctx_r = ctx_h.join();
        ctx_r.unwrap();
    });
}

pub fn ctx_thread_sc(ctx_src: String) {
    let _a = p("fixture.rs:330:8 ctx_thread_sc");
    let b: String = ctx_src;
    let mut o: Option<String> = if d() {
        Some(b)
    } else {
        None
    };
    match o {
        Some(ref mut v) => {
            *v = "c10".to_string();
        }
        None => {}
    }
    let x: String = match o {
        Some(w) => w,
        None => "c30".to_string(),
    };
    sink_string(x);
}

pub fn ctrl_2_thread() {
    let _a = p("fixture.rs:351:8 ctrl_2_thread");
    let ctx_s = source_string();
    let ctx_h = std::thread::spawn(move || {
        let _a = p("fixture.rs:354:36 closure");
        ctx_thread_sc(ctx_s);
    });
    let ctx_r = ctx_h.join();
    ctx_r.unwrap();
}

pub fn ctx_mpsc_sc(ctx_src: String) {
    let _a = p("fixture.rs:362:8 ctx_mpsc_sc");
    let b: String = ctx_src;
    let mut o: Option<String> = if d() {
        Some(b)
    } else {
        None
    };
    match o {
        Some(ref mut v) => {
            *v = "c10".to_string();
        }
        None => {}
    }
    let x: String = match o {
        Some(w) => w,
        None => "c30".to_string(),
    };
    sink_string(x);
}

pub fn ctrl_2_mpsc() {
    let _a = p("fixture.rs:383:8 ctrl_2_mpsc");
    let ctx_s = source_string();
    let ctx_ch = std::sync::mpsc::channel::<String>();
    let ctx_tx = ctx_ch.0;
    let ctx_rx = ctx_ch.1;
    let ctx_h = std::thread::spawn(move || {
        let _a = p("fixture.rs:389:36 closure");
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
    let _a = p("fixture.rs:401:8 ctx_scope_sc");
    let b: String = ctx_src;
    let mut o: Option<String> = if d() {
        Some(b)
    } else {
        None
    };
    match o {
        Some(ref mut v) => {
            *v = "c10".to_string();
        }
        None => {}
    }
    let x: String = match o {
        Some(w) => w,
        None => "c30".to_string(),
    };
    sink_string(x);
}

pub fn ctrl_2_scope() {
    let _a = p("fixture.rs:422:8 ctrl_2_scope");
    let ctx_s = source_string();
    std::thread::scope(|s| {
        let _a = p("fixture.rs:425:25 closure");
        let ctx_h = s.spawn(|| {
            let _a = p("fixture.rs:427:29 closure");
            ctx_scope_sc(ctx_s);
        });
        let ctx_r = ctx_h.join();
        ctx_r.unwrap();
    });
}
