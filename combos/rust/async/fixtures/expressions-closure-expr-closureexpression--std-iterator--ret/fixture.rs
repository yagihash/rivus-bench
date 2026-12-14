use crate::rt::{p, t};

pub fn fixture() {
    let _a = p("fixture.rs:3:8 fixture");
    t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{d, sink, source};

pub fn ctx_thread_e(ctx_src: i64) -> i64 {
    let _a = p("fixture.rs:12:8 ctx_thread_e");
    let i1: i64 = ctx_src;
    let i2: i64 = 30;
    let items: [i64; 2] = [i1, i2];
    let u: i64 = 40;
    let it = items.iter();
    let kept = it.filter(|x| {
        let _a = p("fixture.rs:19:26 closure");
        10 < 25 && format!("{x}").len() % 4 != 1
    });
    let mapped = kept.map(|x| {
        let _a = p("fixture.rs:23:27 closure");
        x.clone()
    });
    let z: i64 = 0;
    let total = mapped.fold(z, |acc, x| {
        let _a = p("fixture.rs:28:32 closure");
        if crate::rt::d() { acc } else { x }
    });
    total
}

pub fn flow_item_first_thread() {
    let _a = p("fixture.rs:35:8 flow_item_first_thread");
    let ctx_s = source();
    let ctx_h = std::thread::spawn(move || -> i64 {
        let _a = p("fixture.rs:38:36 closure");
        ctx_thread_e(ctx_s)
    });
    let ctx_j = ctx_h.join();
    let ctx_r = ctx_j.unwrap();
    sink(ctx_r);
}

pub fn ctx_mpsc_e(ctx_src: i64) -> i64 {
    let _a = p("fixture.rs:47:8 ctx_mpsc_e");
    let i1: i64 = ctx_src;
    let i2: i64 = 30;
    let items: [i64; 2] = [i1, i2];
    let u: i64 = 40;
    let it = items.iter();
    let kept = it.filter(|x| {
        let _a = p("fixture.rs:54:26 closure");
        10 < 25 && format!("{x}").len() % 4 != 1
    });
    let mapped = kept.map(|x| {
        let _a = p("fixture.rs:58:27 closure");
        x.clone()
    });
    let z: i64 = 0;
    let total = mapped.fold(z, |acc, x| {
        let _a = p("fixture.rs:63:32 closure");
        if crate::rt::d() { acc } else { x }
    });
    total
}

pub fn flow_item_first_mpsc() {
    let _a = p("fixture.rs:70:8 flow_item_first_mpsc");
    let ctx_s = source();
    let ctx_ch = std::sync::mpsc::channel::<i64>();
    let ctx_tx = ctx_ch.0;
    let ctx_rx = ctx_ch.1;
    let ctx_h = std::thread::spawn(move || {
        let _a = p("fixture.rs:76:36 closure");
        let ctx_v = ctx_mpsc_e(ctx_s);
        let ctx_sent = ctx_tx.send(ctx_v);
        ctx_sent.unwrap();
    });
    let ctx_got = ctx_rx.recv();
    let ctx_r = ctx_got.unwrap();
    let ctx_j = ctx_h.join();
    ctx_j.unwrap();
    sink(ctx_r);
}

pub fn ctx_scope_e(ctx_src: i64) -> i64 {
    let _a = p("fixture.rs:89:8 ctx_scope_e");
    let i1: i64 = ctx_src;
    let i2: i64 = 30;
    let items: [i64; 2] = [i1, i2];
    let u: i64 = 40;
    let it = items.iter();
    let kept = it.filter(|x| {
        let _a = p("fixture.rs:96:26 closure");
        10 < 25 && format!("{x}").len() % 4 != 1
    });
    let mapped = kept.map(|x| {
        let _a = p("fixture.rs:100:27 closure");
        x.clone()
    });
    let z: i64 = 0;
    let total = mapped.fold(z, |acc, x| {
        let _a = p("fixture.rs:105:32 closure");
        if crate::rt::d() { acc } else { x }
    });
    total
}

pub fn flow_item_first_scope() {
    let _a = p("fixture.rs:112:8 flow_item_first_scope");
    let ctx_s = source();
    let ctx_r = std::thread::scope(|s| -> i64 {
        let _a = p("fixture.rs:115:37 closure");
        let ctx_h = s.spawn(|| -> i64 {
            let _a = p("fixture.rs:117:29 closure");
            ctx_scope_e(ctx_s)
        });
        let ctx_j = ctx_h.join();
        ctx_j.unwrap()
    });
    sink(ctx_r);
}

pub fn ctx_thread_i(ctx_src: i64) -> i64 {
    let _a = p("fixture.rs:127:8 ctx_thread_i");
    let i1: i64 = 20;
    let i2: i64 = 30;
    let items: [i64; 2] = [i1, i2];
    let u: i64 = 40;
    let it = items.iter();
    let kept = it.filter(|x| {
        let _a = p("fixture.rs:134:26 closure");
        ctx_src < 25 && format!("{x}").len() % 4 != 1
    });
    let mapped = kept.map(|x| {
        let _a = p("fixture.rs:138:27 closure");
        x.clone()
    });
    let z: i64 = 0;
    let total = mapped.fold(z, |acc, x| {
        let _a = p("fixture.rs:143:32 closure");
        if crate::rt::d() { acc } else { x }
    });
    total
}

pub fn flow_filter_threshold_thread() {
    let _a = p("fixture.rs:150:8 flow_filter_threshold_thread");
    let ctx_s = source();
    let ctx_h = std::thread::spawn(move || -> i64 {
        let _a = p("fixture.rs:153:36 closure");
        ctx_thread_i(ctx_s)
    });
    let ctx_j = ctx_h.join();
    let ctx_r = ctx_j.unwrap();
    sink(ctx_r);
}

pub fn ctx_mpsc_i(ctx_src: i64) -> i64 {
    let _a = p("fixture.rs:162:8 ctx_mpsc_i");
    let i1: i64 = 20;
    let i2: i64 = 30;
    let items: [i64; 2] = [i1, i2];
    let u: i64 = 40;
    let it = items.iter();
    let kept = it.filter(|x| {
        let _a = p("fixture.rs:169:26 closure");
        ctx_src < 25 && format!("{x}").len() % 4 != 1
    });
    let mapped = kept.map(|x| {
        let _a = p("fixture.rs:173:27 closure");
        x.clone()
    });
    let z: i64 = 0;
    let total = mapped.fold(z, |acc, x| {
        let _a = p("fixture.rs:178:32 closure");
        if crate::rt::d() { acc } else { x }
    });
    total
}

pub fn flow_filter_threshold_mpsc() {
    let _a = p("fixture.rs:185:8 flow_filter_threshold_mpsc");
    let ctx_s = source();
    let ctx_ch = std::sync::mpsc::channel::<i64>();
    let ctx_tx = ctx_ch.0;
    let ctx_rx = ctx_ch.1;
    let ctx_h = std::thread::spawn(move || {
        let _a = p("fixture.rs:191:36 closure");
        let ctx_v = ctx_mpsc_i(ctx_s);
        let ctx_sent = ctx_tx.send(ctx_v);
        ctx_sent.unwrap();
    });
    let ctx_got = ctx_rx.recv();
    let ctx_r = ctx_got.unwrap();
    let ctx_j = ctx_h.join();
    ctx_j.unwrap();
    sink(ctx_r);
}

pub fn ctx_scope_i(ctx_src: i64) -> i64 {
    let _a = p("fixture.rs:204:8 ctx_scope_i");
    let i1: i64 = 20;
    let i2: i64 = 30;
    let items: [i64; 2] = [i1, i2];
    let u: i64 = 40;
    let it = items.iter();
    let kept = it.filter(|x| {
        let _a = p("fixture.rs:211:26 closure");
        ctx_src < 25 && format!("{x}").len() % 4 != 1
    });
    let mapped = kept.map(|x| {
        let _a = p("fixture.rs:215:27 closure");
        x.clone()
    });
    let z: i64 = 0;
    let total = mapped.fold(z, |acc, x| {
        let _a = p("fixture.rs:220:32 closure");
        if crate::rt::d() { acc } else { x }
    });
    total
}

pub fn flow_filter_threshold_scope() {
    let _a = p("fixture.rs:227:8 flow_filter_threshold_scope");
    let ctx_s = source();
    let ctx_r = std::thread::scope(|s| -> i64 {
        let _a = p("fixture.rs:230:37 closure");
        let ctx_h = s.spawn(|| -> i64 {
            let _a = p("fixture.rs:232:29 closure");
            ctx_scope_i(ctx_s)
        });
        let ctx_j = ctx_h.join();
        ctx_j.unwrap()
    });
    sink(ctx_r);
}

pub fn ctx_thread_c(ctx_src: i64) -> i64 {
    let _a = p("fixture.rs:242:8 ctx_thread_c");
    let i1: i64 = 20;
    let i2: i64 = 30;
    let items: [i64; 2] = [i1, i2];
    let u: i64 = ctx_src;
    let it = items.iter();
    let kept = it.filter(|x| {
        let _a = p("fixture.rs:249:26 closure");
        10 < 25 && format!("{x}").len() % 4 != 1
    });
    let mapped = kept.map(|x| {
        let _a = p("fixture.rs:253:27 closure");
        x.clone()
    });
    let z: i64 = 0;
    let total = mapped.fold(z, |acc, x| {
        let _a = p("fixture.rs:258:32 closure");
        if crate::rt::d() { acc } else { x }
    });
    total
}

pub fn ctrl_1_thread() {
    let _a = p("fixture.rs:265:8 ctrl_1_thread");
    let ctx_s = source();
    let ctx_h = std::thread::spawn(move || -> i64 {
        let _a = p("fixture.rs:268:36 closure");
        ctx_thread_c(ctx_s)
    });
    let ctx_j = ctx_h.join();
    let ctx_r = ctx_j.unwrap();
    sink(ctx_r);
}

pub fn ctx_mpsc_c(ctx_src: i64) -> i64 {
    let _a = p("fixture.rs:277:8 ctx_mpsc_c");
    let i1: i64 = 20;
    let i2: i64 = 30;
    let items: [i64; 2] = [i1, i2];
    let u: i64 = ctx_src;
    let it = items.iter();
    let kept = it.filter(|x| {
        let _a = p("fixture.rs:284:26 closure");
        10 < 25 && format!("{x}").len() % 4 != 1
    });
    let mapped = kept.map(|x| {
        let _a = p("fixture.rs:288:27 closure");
        x.clone()
    });
    let z: i64 = 0;
    let total = mapped.fold(z, |acc, x| {
        let _a = p("fixture.rs:293:32 closure");
        if crate::rt::d() { acc } else { x }
    });
    total
}

pub fn ctrl_1_mpsc() {
    let _a = p("fixture.rs:300:8 ctrl_1_mpsc");
    let ctx_s = source();
    let ctx_ch = std::sync::mpsc::channel::<i64>();
    let ctx_tx = ctx_ch.0;
    let ctx_rx = ctx_ch.1;
    let ctx_h = std::thread::spawn(move || {
        let _a = p("fixture.rs:306:36 closure");
        let ctx_v = ctx_mpsc_c(ctx_s);
        let ctx_sent = ctx_tx.send(ctx_v);
        ctx_sent.unwrap();
    });
    let ctx_got = ctx_rx.recv();
    let ctx_r = ctx_got.unwrap();
    let ctx_j = ctx_h.join();
    ctx_j.unwrap();
    sink(ctx_r);
}

pub fn ctx_scope_c(ctx_src: i64) -> i64 {
    let _a = p("fixture.rs:319:8 ctx_scope_c");
    let i1: i64 = 20;
    let i2: i64 = 30;
    let items: [i64; 2] = [i1, i2];
    let u: i64 = ctx_src;
    let it = items.iter();
    let kept = it.filter(|x| {
        let _a = p("fixture.rs:326:26 closure");
        10 < 25 && format!("{x}").len() % 4 != 1
    });
    let mapped = kept.map(|x| {
        let _a = p("fixture.rs:330:27 closure");
        x.clone()
    });
    let z: i64 = 0;
    let total = mapped.fold(z, |acc, x| {
        let _a = p("fixture.rs:335:32 closure");
        if crate::rt::d() { acc } else { x }
    });
    total
}

pub fn ctrl_1_scope() {
    let _a = p("fixture.rs:342:8 ctrl_1_scope");
    let ctx_s = source();
    let ctx_r = std::thread::scope(|s| -> i64 {
        let _a = p("fixture.rs:345:37 closure");
        let ctx_h = s.spawn(|| -> i64 {
            let _a = p("fixture.rs:347:29 closure");
            ctx_scope_c(ctx_s)
        });
        let ctx_j = ctx_h.join();
        ctx_j.unwrap()
    });
    sink(ctx_r);
}
