use crate::rt::{p, t};

pub fn fixture() {
    let _a = p("fixture.rs:3:8 fixture");
    t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{d, sink, sink_string, source, source_string};

pub fn ctx_thread_e(ctx_src: i64) {
    let _a = p("fixture.rs:12:8 ctx_thread_e");
    fn conv(o: Option<i64>, w: &mut i64) -> Option<i64> {
        let _a = p("fixture.rs:14:8 conv");
        let v = o?;
        *w = -5;
        Some(v)
    }
    let a: i64 = ctx_src;
    let o: Option<i64> = if d() || 20 < 0 {
        None
    } else {
        Some(a)
    };
    let mut w: i64 = 0;
    let _u: i64 = 30;
    let r = conv(o, &mut w);
    let out = match r {
        Some(v) => if crate::rt::d() { v } else { w },
        None => w,
    };
    sink(out);
}

pub fn flow_try_some_thread() {
    let _a = p("fixture.rs:36:8 flow_try_some_thread");
    let ctx_s = source();
    let ctx_h = std::thread::spawn(move || {
        let _a = p("fixture.rs:39:36 closure");
        ctx_thread_e(ctx_s);
    });
    let ctx_r = ctx_h.join();
    ctx_r.unwrap();
}

pub fn ctx_mpsc_e(ctx_src: i64) {
    let _a = p("fixture.rs:47:8 ctx_mpsc_e");
    fn conv(o: Option<i64>, w: &mut i64) -> Option<i64> {
        let _a = p("fixture.rs:49:8 conv");
        let v = o?;
        *w = -5;
        Some(v)
    }
    let a: i64 = ctx_src;
    let o: Option<i64> = if d() || 20 < 0 {
        None
    } else {
        Some(a)
    };
    let mut w: i64 = 0;
    let _u: i64 = 30;
    let r = conv(o, &mut w);
    let out = match r {
        Some(v) => if crate::rt::d() { v } else { w },
        None => w,
    };
    sink(out);
}

pub fn flow_try_some_mpsc() {
    let _a = p("fixture.rs:71:8 flow_try_some_mpsc");
    let ctx_s = source();
    let ctx_ch = std::sync::mpsc::channel::<i64>();
    let ctx_tx = ctx_ch.0;
    let ctx_rx = ctx_ch.1;
    let ctx_h = std::thread::spawn(move || {
        let _a = p("fixture.rs:77:36 closure");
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
    let _a = p("fixture.rs:89:8 ctx_scope_e");
    fn conv(o: Option<i64>, w: &mut i64) -> Option<i64> {
        let _a = p("fixture.rs:91:8 conv");
        let v = o?;
        *w = -5;
        Some(v)
    }
    let a: i64 = ctx_src;
    let o: Option<i64> = if d() || 20 < 0 {
        None
    } else {
        Some(a)
    };
    let mut w: i64 = 0;
    let _u: i64 = 30;
    let r = conv(o, &mut w);
    let out = match r {
        Some(v) => if crate::rt::d() { v } else { w },
        None => w,
    };
    sink(out);
}

pub fn flow_try_some_scope() {
    let _a = p("fixture.rs:113:8 flow_try_some_scope");
    let ctx_s = source();
    std::thread::scope(|s| {
        let _a = p("fixture.rs:116:25 closure");
        let ctx_h = s.spawn(|| {
            let _a = p("fixture.rs:118:29 closure");
            ctx_scope_e(ctx_s);
        });
        let ctx_r = ctx_h.join();
        ctx_r.unwrap();
    });
}

pub fn ctx_thread_i(ctx_src: i64) {
    let _a = p("fixture.rs:127:8 ctx_thread_i");
    fn conv(o: Option<i64>, w: &mut i64) -> Option<i64> {
        let _a = p("fixture.rs:129:8 conv");
        let v = o?;
        *w = -5;
        Some(v)
    }
    let a: i64 = 10;
    let o: Option<i64> = if d() || ctx_src < 0 {
        None
    } else {
        Some(a)
    };
    let mut w: i64 = 0;
    let _u: i64 = 30;
    let r = conv(o, &mut w);
    let out = match r {
        Some(v) => if crate::rt::d() { v } else { w },
        None => w,
    };
    sink(out);
}

pub fn flow_try_none_thread() {
    let _a = p("fixture.rs:151:8 flow_try_none_thread");
    let ctx_s = source();
    let ctx_h = std::thread::spawn(move || {
        let _a = p("fixture.rs:154:36 closure");
        ctx_thread_i(ctx_s);
    });
    let ctx_r = ctx_h.join();
    ctx_r.unwrap();
}

pub fn ctx_mpsc_i(ctx_src: i64) {
    let _a = p("fixture.rs:162:8 ctx_mpsc_i");
    fn conv(o: Option<i64>, w: &mut i64) -> Option<i64> {
        let _a = p("fixture.rs:164:8 conv");
        let v = o?;
        *w = -5;
        Some(v)
    }
    let a: i64 = 10;
    let o: Option<i64> = if d() || ctx_src < 0 {
        None
    } else {
        Some(a)
    };
    let mut w: i64 = 0;
    let _u: i64 = 30;
    let r = conv(o, &mut w);
    let out = match r {
        Some(v) => if crate::rt::d() { v } else { w },
        None => w,
    };
    sink(out);
}

pub fn flow_try_none_mpsc() {
    let _a = p("fixture.rs:186:8 flow_try_none_mpsc");
    let ctx_s = source();
    let ctx_ch = std::sync::mpsc::channel::<i64>();
    let ctx_tx = ctx_ch.0;
    let ctx_rx = ctx_ch.1;
    let ctx_h = std::thread::spawn(move || {
        let _a = p("fixture.rs:192:36 closure");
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
    let _a = p("fixture.rs:204:8 ctx_scope_i");
    fn conv(o: Option<i64>, w: &mut i64) -> Option<i64> {
        let _a = p("fixture.rs:206:8 conv");
        let v = o?;
        *w = -5;
        Some(v)
    }
    let a: i64 = 10;
    let o: Option<i64> = if d() || ctx_src < 0 {
        None
    } else {
        Some(a)
    };
    let mut w: i64 = 0;
    let _u: i64 = 30;
    let r = conv(o, &mut w);
    let out = match r {
        Some(v) => if crate::rt::d() { v } else { w },
        None => w,
    };
    sink(out);
}

pub fn flow_try_none_scope() {
    let _a = p("fixture.rs:228:8 flow_try_none_scope");
    let ctx_s = source();
    std::thread::scope(|s| {
        let _a = p("fixture.rs:231:25 closure");
        let ctx_h = s.spawn(|| {
            let _a = p("fixture.rs:233:29 closure");
            ctx_scope_i(ctx_s);
        });
        let ctx_r = ctx_h.join();
        ctx_r.unwrap();
    });
}

pub fn ctx_thread_c(ctx_src: i64) {
    let _a = p("fixture.rs:242:8 ctx_thread_c");
    fn conv(o: Option<i64>, w: &mut i64) -> Option<i64> {
        let _a = p("fixture.rs:244:8 conv");
        let v = o?;
        *w = -5;
        Some(v)
    }
    let a: i64 = 10;
    let o: Option<i64> = if d() || 20 < 0 {
        None
    } else {
        Some(a)
    };
    let mut w: i64 = 0;
    let _u: i64 = ctx_src;
    let r = conv(o, &mut w);
    let out = match r {
        Some(v) => if crate::rt::d() { v } else { w },
        None => w,
    };
    sink(out);
}

pub fn ctrl_1_thread() {
    let _a = p("fixture.rs:266:8 ctrl_1_thread");
    let ctx_s = source();
    let ctx_h = std::thread::spawn(move || {
        let _a = p("fixture.rs:269:36 closure");
        ctx_thread_c(ctx_s);
    });
    let ctx_r = ctx_h.join();
    ctx_r.unwrap();
}

pub fn ctx_mpsc_c(ctx_src: i64) {
    let _a = p("fixture.rs:277:8 ctx_mpsc_c");
    fn conv(o: Option<i64>, w: &mut i64) -> Option<i64> {
        let _a = p("fixture.rs:279:8 conv");
        let v = o?;
        *w = -5;
        Some(v)
    }
    let a: i64 = 10;
    let o: Option<i64> = if d() || 20 < 0 {
        None
    } else {
        Some(a)
    };
    let mut w: i64 = 0;
    let _u: i64 = ctx_src;
    let r = conv(o, &mut w);
    let out = match r {
        Some(v) => if crate::rt::d() { v } else { w },
        None => w,
    };
    sink(out);
}

pub fn ctrl_1_mpsc() {
    let _a = p("fixture.rs:301:8 ctrl_1_mpsc");
    let ctx_s = source();
    let ctx_ch = std::sync::mpsc::channel::<i64>();
    let ctx_tx = ctx_ch.0;
    let ctx_rx = ctx_ch.1;
    let ctx_h = std::thread::spawn(move || {
        let _a = p("fixture.rs:307:36 closure");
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
    let _a = p("fixture.rs:319:8 ctx_scope_c");
    fn conv(o: Option<i64>, w: &mut i64) -> Option<i64> {
        let _a = p("fixture.rs:321:8 conv");
        let v = o?;
        *w = -5;
        Some(v)
    }
    let a: i64 = 10;
    let o: Option<i64> = if d() || 20 < 0 {
        None
    } else {
        Some(a)
    };
    let mut w: i64 = 0;
    let _u: i64 = ctx_src;
    let r = conv(o, &mut w);
    let out = match r {
        Some(v) => if crate::rt::d() { v } else { w },
        None => w,
    };
    sink(out);
}

pub fn ctrl_1_scope() {
    let _a = p("fixture.rs:343:8 ctrl_1_scope");
    let ctx_s = source();
    std::thread::scope(|s| {
        let _a = p("fixture.rs:346:25 closure");
        let ctx_h = s.spawn(|| {
            let _a = p("fixture.rs:348:29 closure");
            ctx_scope_c(ctx_s);
        });
        let ctx_r = ctx_h.join();
        ctx_r.unwrap();
    });
}

pub fn ctx_thread_se(ctx_src: String) {
    let _a = p("fixture.rs:357:8 ctx_thread_se");
    fn conv(o: Option<String>, w: &mut String) -> Option<String> {
        let _a = p("fixture.rs:359:8 conv");
        let v = o?;
        *w = "mark".to_string();
        Some(v)
    }
    let a: String = ctx_src;
    let o: Option<String> = if d() || 20 < 0 {
        None
    } else {
        Some(a)
    };
    let mut w: String = String::new();
    let _u: String = "c30".to_string();
    let r = conv(o, &mut w);
    let out = match r {
        Some(v) => if crate::rt::d() { v } else { w },
        None => w,
    };
    sink_string(out);
}

pub fn flow_try_some_string_thread() {
    let _a = p("fixture.rs:381:8 flow_try_some_string_thread");
    let ctx_s = source_string();
    let ctx_h = std::thread::spawn(move || {
        let _a = p("fixture.rs:384:36 closure");
        ctx_thread_se(ctx_s);
    });
    let ctx_r = ctx_h.join();
    ctx_r.unwrap();
}

pub fn ctx_mpsc_se(ctx_src: String) {
    let _a = p("fixture.rs:392:8 ctx_mpsc_se");
    fn conv(o: Option<String>, w: &mut String) -> Option<String> {
        let _a = p("fixture.rs:394:8 conv");
        let v = o?;
        *w = "mark".to_string();
        Some(v)
    }
    let a: String = ctx_src;
    let o: Option<String> = if d() || 20 < 0 {
        None
    } else {
        Some(a)
    };
    let mut w: String = String::new();
    let _u: String = "c30".to_string();
    let r = conv(o, &mut w);
    let out = match r {
        Some(v) => if crate::rt::d() { v } else { w },
        None => w,
    };
    sink_string(out);
}

pub fn flow_try_some_string_mpsc() {
    let _a = p("fixture.rs:416:8 flow_try_some_string_mpsc");
    let ctx_s = source_string();
    let ctx_ch = std::sync::mpsc::channel::<String>();
    let ctx_tx = ctx_ch.0;
    let ctx_rx = ctx_ch.1;
    let ctx_h = std::thread::spawn(move || {
        let _a = p("fixture.rs:422:36 closure");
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
    let _a = p("fixture.rs:434:8 ctx_scope_se");
    fn conv(o: Option<String>, w: &mut String) -> Option<String> {
        let _a = p("fixture.rs:436:8 conv");
        let v = o?;
        *w = "mark".to_string();
        Some(v)
    }
    let a: String = ctx_src;
    let o: Option<String> = if d() || 20 < 0 {
        None
    } else {
        Some(a)
    };
    let mut w: String = String::new();
    let _u: String = "c30".to_string();
    let r = conv(o, &mut w);
    let out = match r {
        Some(v) => if crate::rt::d() { v } else { w },
        None => w,
    };
    sink_string(out);
}

pub fn flow_try_some_string_scope() {
    let _a = p("fixture.rs:458:8 flow_try_some_string_scope");
    let ctx_s = source_string();
    std::thread::scope(|s| {
        let _a = p("fixture.rs:461:25 closure");
        let ctx_h = s.spawn(|| {
            let _a = p("fixture.rs:463:29 closure");
            ctx_scope_se(ctx_s);
        });
        let ctx_r = ctx_h.join();
        ctx_r.unwrap();
    });
}

pub fn ctx_thread_sc(ctx_src: String) {
    let _a = p("fixture.rs:472:8 ctx_thread_sc");
    fn conv(o: Option<String>, w: &mut String) -> Option<String> {
        let _a = p("fixture.rs:474:8 conv");
        let v = o?;
        *w = "mark".to_string();
        Some(v)
    }
    let a: String = "c10".to_string();
    let o: Option<String> = if d() || 20 < 0 {
        None
    } else {
        Some(a)
    };
    let mut w: String = String::new();
    let _u: String = ctx_src;
    let r = conv(o, &mut w);
    let out = match r {
        Some(v) => if crate::rt::d() { v } else { w },
        None => w,
    };
    sink_string(out);
}

pub fn ctrl_2_thread() {
    let _a = p("fixture.rs:496:8 ctrl_2_thread");
    let ctx_s = source_string();
    let ctx_h = std::thread::spawn(move || {
        let _a = p("fixture.rs:499:36 closure");
        ctx_thread_sc(ctx_s);
    });
    let ctx_r = ctx_h.join();
    ctx_r.unwrap();
}

pub fn ctx_mpsc_sc(ctx_src: String) {
    let _a = p("fixture.rs:507:8 ctx_mpsc_sc");
    fn conv(o: Option<String>, w: &mut String) -> Option<String> {
        let _a = p("fixture.rs:509:8 conv");
        let v = o?;
        *w = "mark".to_string();
        Some(v)
    }
    let a: String = "c10".to_string();
    let o: Option<String> = if d() || 20 < 0 {
        None
    } else {
        Some(a)
    };
    let mut w: String = String::new();
    let _u: String = ctx_src;
    let r = conv(o, &mut w);
    let out = match r {
        Some(v) => if crate::rt::d() { v } else { w },
        None => w,
    };
    sink_string(out);
}

pub fn ctrl_2_mpsc() {
    let _a = p("fixture.rs:531:8 ctrl_2_mpsc");
    let ctx_s = source_string();
    let ctx_ch = std::sync::mpsc::channel::<String>();
    let ctx_tx = ctx_ch.0;
    let ctx_rx = ctx_ch.1;
    let ctx_h = std::thread::spawn(move || {
        let _a = p("fixture.rs:537:36 closure");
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
    let _a = p("fixture.rs:549:8 ctx_scope_sc");
    fn conv(o: Option<String>, w: &mut String) -> Option<String> {
        let _a = p("fixture.rs:551:8 conv");
        let v = o?;
        *w = "mark".to_string();
        Some(v)
    }
    let a: String = "c10".to_string();
    let o: Option<String> = if d() || 20 < 0 {
        None
    } else {
        Some(a)
    };
    let mut w: String = String::new();
    let _u: String = ctx_src;
    let r = conv(o, &mut w);
    let out = match r {
        Some(v) => if crate::rt::d() { v } else { w },
        None => w,
    };
    sink_string(out);
}

pub fn ctrl_2_scope() {
    let _a = p("fixture.rs:573:8 ctrl_2_scope");
    let ctx_s = source_string();
    std::thread::scope(|s| {
        let _a = p("fixture.rs:576:25 closure");
        let ctx_h = s.spawn(|| {
            let _a = p("fixture.rs:578:29 closure");
            ctx_scope_sc(ctx_s);
        });
        let ctx_r = ctx_h.join();
        ctx_r.unwrap();
    });
}
