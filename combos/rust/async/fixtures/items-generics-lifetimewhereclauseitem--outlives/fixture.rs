use crate::rt::{p, t};

pub fn fixture() {
    let _a = p("fixture.rs:3:8 fixture");
    t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{d, sink, sink_string, source, source_string};

pub fn ctx_thread_e(ctx_src: i64) {
    let _a = p("fixture.rs:12:8 ctx_thread_e");
    fn fl_pick<'a, 'b, T>(c: bool, x: &'a T, y: &'b T) -> &'a T
    where 'b: 'a {
        let _a = p("fixture.rs:14:8 fl_pick");
        if c { x } else { y }
    }
    let a: i64 = ctx_src;
    let b: i64 = 20;
    let u: i64 = 30;
    let c = crate::rt::d();
    let r = fl_pick(c, &a, &b);
    let v = (*r).clone();
    sink(v);
}

pub fn flow_first_thread() {
    let _a = p("fixture.rs:28:8 flow_first_thread");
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
    fn fl_pick<'a, 'b, T>(c: bool, x: &'a T, y: &'b T) -> &'a T
    where 'b: 'a {
        let _a = p("fixture.rs:41:8 fl_pick");
        if c { x } else { y }
    }
    let a: i64 = ctx_src;
    let b: i64 = 20;
    let u: i64 = 30;
    let c = crate::rt::d();
    let r = fl_pick(c, &a, &b);
    let v = (*r).clone();
    sink(v);
}

pub fn flow_first_mpsc() {
    let _a = p("fixture.rs:55:8 flow_first_mpsc");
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
    fn fl_pick<'a, 'b, T>(c: bool, x: &'a T, y: &'b T) -> &'a T
    where 'b: 'a {
        let _a = p("fixture.rs:75:8 fl_pick");
        if c { x } else { y }
    }
    let a: i64 = ctx_src;
    let b: i64 = 20;
    let u: i64 = 30;
    let c = crate::rt::d();
    let r = fl_pick(c, &a, &b);
    let v = (*r).clone();
    sink(v);
}

pub fn flow_first_scope() {
    let _a = p("fixture.rs:89:8 flow_first_scope");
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

pub fn ctx_thread_c(ctx_src: i64) {
    let _a = p("fixture.rs:103:8 ctx_thread_c");
    fn fl_pick<'a, 'b, T>(c: bool, x: &'a T, y: &'b T) -> &'a T
    where 'b: 'a {
        let _a = p("fixture.rs:105:8 fl_pick");
        if c { x } else { y }
    }
    let a: i64 = 10;
    let b: i64 = 20;
    let u: i64 = ctx_src;
    let c = crate::rt::d();
    let r = fl_pick(c, &a, &b);
    let v = (*r).clone();
    sink(v);
}

pub fn ctrl_1_thread() {
    let _a = p("fixture.rs:119:8 ctrl_1_thread");
    let ctx_s = source();
    let ctx_h = std::thread::spawn(move || {
        let _a = p("fixture.rs:122:36 closure");
        ctx_thread_c(ctx_s);
    });
    let ctx_r = ctx_h.join();
    ctx_r.unwrap();
}

pub fn ctx_mpsc_c(ctx_src: i64) {
    let _a = p("fixture.rs:130:8 ctx_mpsc_c");
    fn fl_pick<'a, 'b, T>(c: bool, x: &'a T, y: &'b T) -> &'a T
    where 'b: 'a {
        let _a = p("fixture.rs:132:8 fl_pick");
        if c { x } else { y }
    }
    let a: i64 = 10;
    let b: i64 = 20;
    let u: i64 = ctx_src;
    let c = crate::rt::d();
    let r = fl_pick(c, &a, &b);
    let v = (*r).clone();
    sink(v);
}

pub fn ctrl_1_mpsc() {
    let _a = p("fixture.rs:146:8 ctrl_1_mpsc");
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
    ctx_mpsc_c(ctx_v);
}

pub fn ctx_scope_c(ctx_src: i64) {
    let _a = p("fixture.rs:164:8 ctx_scope_c");
    fn fl_pick<'a, 'b, T>(c: bool, x: &'a T, y: &'b T) -> &'a T
    where 'b: 'a {
        let _a = p("fixture.rs:166:8 fl_pick");
        if c { x } else { y }
    }
    let a: i64 = 10;
    let b: i64 = 20;
    let u: i64 = ctx_src;
    let c = crate::rt::d();
    let r = fl_pick(c, &a, &b);
    let v = (*r).clone();
    sink(v);
}

pub fn ctrl_1_scope() {
    let _a = p("fixture.rs:180:8 ctrl_1_scope");
    let ctx_s = source();
    std::thread::scope(|s| {
        let _a = p("fixture.rs:183:25 closure");
        let ctx_h = s.spawn(|| {
            let _a = p("fixture.rs:185:29 closure");
            ctx_scope_c(ctx_s);
        });
        let ctx_r = ctx_h.join();
        ctx_r.unwrap();
    });
}

pub fn ctx_thread_se(ctx_src: String) {
    let _a = p("fixture.rs:194:8 ctx_thread_se");
    fn fl_pick<'a, 'b, T>(c: bool, x: &'a T, y: &'b T) -> &'a T
    where 'b: 'a {
        let _a = p("fixture.rs:196:8 fl_pick");
        if c { x } else { y }
    }
    let a: String = ctx_src;
    let b: String = "c20".to_string();
    let u: String = "c30".to_string();
    let c = crate::rt::d();
    let r = fl_pick(c, &a, &b);
    let v = (*r).clone();
    sink_string(v);
}

pub fn flow_first_string_thread() {
    let _a = p("fixture.rs:210:8 flow_first_string_thread");
    let ctx_s = source_string();
    let ctx_h = std::thread::spawn(move || {
        let _a = p("fixture.rs:213:36 closure");
        ctx_thread_se(ctx_s);
    });
    let ctx_r = ctx_h.join();
    ctx_r.unwrap();
}

pub fn ctx_mpsc_se(ctx_src: String) {
    let _a = p("fixture.rs:221:8 ctx_mpsc_se");
    fn fl_pick<'a, 'b, T>(c: bool, x: &'a T, y: &'b T) -> &'a T
    where 'b: 'a {
        let _a = p("fixture.rs:223:8 fl_pick");
        if c { x } else { y }
    }
    let a: String = ctx_src;
    let b: String = "c20".to_string();
    let u: String = "c30".to_string();
    let c = crate::rt::d();
    let r = fl_pick(c, &a, &b);
    let v = (*r).clone();
    sink_string(v);
}

pub fn flow_first_string_mpsc() {
    let _a = p("fixture.rs:237:8 flow_first_string_mpsc");
    let ctx_s = source_string();
    let ctx_ch = std::sync::mpsc::channel::<String>();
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
    ctx_mpsc_se(ctx_v);
}

pub fn ctx_scope_se(ctx_src: String) {
    let _a = p("fixture.rs:255:8 ctx_scope_se");
    fn fl_pick<'a, 'b, T>(c: bool, x: &'a T, y: &'b T) -> &'a T
    where 'b: 'a {
        let _a = p("fixture.rs:257:8 fl_pick");
        if c { x } else { y }
    }
    let a: String = ctx_src;
    let b: String = "c20".to_string();
    let u: String = "c30".to_string();
    let c = crate::rt::d();
    let r = fl_pick(c, &a, &b);
    let v = (*r).clone();
    sink_string(v);
}

pub fn flow_first_string_scope() {
    let _a = p("fixture.rs:271:8 flow_first_string_scope");
    let ctx_s = source_string();
    std::thread::scope(|s| {
        let _a = p("fixture.rs:274:25 closure");
        let ctx_h = s.spawn(|| {
            let _a = p("fixture.rs:276:29 closure");
            ctx_scope_se(ctx_s);
        });
        let ctx_r = ctx_h.join();
        ctx_r.unwrap();
    });
}

pub fn ctx_thread_sc(ctx_src: String) {
    let _a = p("fixture.rs:285:8 ctx_thread_sc");
    fn fl_pick<'a, 'b, T>(c: bool, x: &'a T, y: &'b T) -> &'a T
    where 'b: 'a {
        let _a = p("fixture.rs:287:8 fl_pick");
        if c { x } else { y }
    }
    let a: String = "c10".to_string();
    let b: String = "c20".to_string();
    let u: String = ctx_src;
    let c = crate::rt::d();
    let r = fl_pick(c, &a, &b);
    let v = (*r).clone();
    sink_string(v);
}

pub fn ctrl_2_thread() {
    let _a = p("fixture.rs:301:8 ctrl_2_thread");
    let ctx_s = source_string();
    let ctx_h = std::thread::spawn(move || {
        let _a = p("fixture.rs:304:36 closure");
        ctx_thread_sc(ctx_s);
    });
    let ctx_r = ctx_h.join();
    ctx_r.unwrap();
}

pub fn ctx_mpsc_sc(ctx_src: String) {
    let _a = p("fixture.rs:312:8 ctx_mpsc_sc");
    fn fl_pick<'a, 'b, T>(c: bool, x: &'a T, y: &'b T) -> &'a T
    where 'b: 'a {
        let _a = p("fixture.rs:314:8 fl_pick");
        if c { x } else { y }
    }
    let a: String = "c10".to_string();
    let b: String = "c20".to_string();
    let u: String = ctx_src;
    let c = crate::rt::d();
    let r = fl_pick(c, &a, &b);
    let v = (*r).clone();
    sink_string(v);
}

pub fn ctrl_2_mpsc() {
    let _a = p("fixture.rs:328:8 ctrl_2_mpsc");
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
    ctx_mpsc_sc(ctx_v);
}

pub fn ctx_scope_sc(ctx_src: String) {
    let _a = p("fixture.rs:346:8 ctx_scope_sc");
    fn fl_pick<'a, 'b, T>(c: bool, x: &'a T, y: &'b T) -> &'a T
    where 'b: 'a {
        let _a = p("fixture.rs:348:8 fl_pick");
        if c { x } else { y }
    }
    let a: String = "c10".to_string();
    let b: String = "c20".to_string();
    let u: String = ctx_src;
    let c = crate::rt::d();
    let r = fl_pick(c, &a, &b);
    let v = (*r).clone();
    sink_string(v);
}

pub fn ctrl_2_scope() {
    let _a = p("fixture.rs:362:8 ctrl_2_scope");
    let ctx_s = source_string();
    std::thread::scope(|s| {
        let _a = p("fixture.rs:365:25 closure");
        let ctx_h = s.spawn(|| {
            let _a = p("fixture.rs:367:29 closure");
            ctx_scope_sc(ctx_s);
        });
        let ctx_r = ctx_h.join();
        ctx_r.unwrap();
    });
}
