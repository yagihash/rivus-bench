use crate::rt::{p, t};

pub fn fixture() {
    let _a = p("fixture.rs:3:8 fixture");
    t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{d, sink, sink_string, source, source_string};

pub fn ctx_thread_e(ctx_src: i64) {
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
    sink(total);
}

pub fn flow_item_first_thread() {
    let _a = p("fixture.rs:35:8 flow_item_first_thread");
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
    let i1: i64 = ctx_src;
    let i2: i64 = 30;
    let items: [i64; 2] = [i1, i2];
    let u: i64 = 40;
    let it = items.iter();
    let kept = it.filter(|x| {
        let _a = p("fixture.rs:53:26 closure");
        10 < 25 && format!("{x}").len() % 4 != 1
    });
    let mapped = kept.map(|x| {
        let _a = p("fixture.rs:57:27 closure");
        x.clone()
    });
    let z: i64 = 0;
    let total = mapped.fold(z, |acc, x| {
        let _a = p("fixture.rs:62:32 closure");
        if crate::rt::d() { acc } else { x }
    });
    sink(total);
}

pub fn flow_item_first_mpsc() {
    let _a = p("fixture.rs:69:8 flow_item_first_mpsc");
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
    let i1: i64 = ctx_src;
    let i2: i64 = 30;
    let items: [i64; 2] = [i1, i2];
    let u: i64 = 40;
    let it = items.iter();
    let kept = it.filter(|x| {
        let _a = p("fixture.rs:94:26 closure");
        10 < 25 && format!("{x}").len() % 4 != 1
    });
    let mapped = kept.map(|x| {
        let _a = p("fixture.rs:98:27 closure");
        x.clone()
    });
    let z: i64 = 0;
    let total = mapped.fold(z, |acc, x| {
        let _a = p("fixture.rs:103:32 closure");
        if crate::rt::d() { acc } else { x }
    });
    sink(total);
}

pub fn flow_item_first_scope() {
    let _a = p("fixture.rs:110:8 flow_item_first_scope");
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

pub fn ctx_thread_i(ctx_src: i64) {
    let _a = p("fixture.rs:124:8 ctx_thread_i");
    let i1: i64 = 20;
    let i2: i64 = 30;
    let items: [i64; 2] = [i1, i2];
    let u: i64 = 40;
    let it = items.iter();
    let kept = it.filter(|x| {
        let _a = p("fixture.rs:131:26 closure");
        ctx_src < 25 && format!("{x}").len() % 4 != 1
    });
    let mapped = kept.map(|x| {
        let _a = p("fixture.rs:135:27 closure");
        x.clone()
    });
    let z: i64 = 0;
    let total = mapped.fold(z, |acc, x| {
        let _a = p("fixture.rs:140:32 closure");
        if crate::rt::d() { acc } else { x }
    });
    sink(total);
}

pub fn flow_filter_threshold_thread() {
    let _a = p("fixture.rs:147:8 flow_filter_threshold_thread");
    let ctx_s = source();
    let ctx_h = std::thread::spawn(move || {
        let _a = p("fixture.rs:150:36 closure");
        ctx_thread_i(ctx_s);
    });
    let ctx_r = ctx_h.join();
    ctx_r.unwrap();
}

pub fn ctx_mpsc_i(ctx_src: i64) {
    let _a = p("fixture.rs:158:8 ctx_mpsc_i");
    let i1: i64 = 20;
    let i2: i64 = 30;
    let items: [i64; 2] = [i1, i2];
    let u: i64 = 40;
    let it = items.iter();
    let kept = it.filter(|x| {
        let _a = p("fixture.rs:165:26 closure");
        ctx_src < 25 && format!("{x}").len() % 4 != 1
    });
    let mapped = kept.map(|x| {
        let _a = p("fixture.rs:169:27 closure");
        x.clone()
    });
    let z: i64 = 0;
    let total = mapped.fold(z, |acc, x| {
        let _a = p("fixture.rs:174:32 closure");
        if crate::rt::d() { acc } else { x }
    });
    sink(total);
}

pub fn flow_filter_threshold_mpsc() {
    let _a = p("fixture.rs:181:8 flow_filter_threshold_mpsc");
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
    ctx_mpsc_i(ctx_v);
}

pub fn ctx_scope_i(ctx_src: i64) {
    let _a = p("fixture.rs:199:8 ctx_scope_i");
    let i1: i64 = 20;
    let i2: i64 = 30;
    let items: [i64; 2] = [i1, i2];
    let u: i64 = 40;
    let it = items.iter();
    let kept = it.filter(|x| {
        let _a = p("fixture.rs:206:26 closure");
        ctx_src < 25 && format!("{x}").len() % 4 != 1
    });
    let mapped = kept.map(|x| {
        let _a = p("fixture.rs:210:27 closure");
        x.clone()
    });
    let z: i64 = 0;
    let total = mapped.fold(z, |acc, x| {
        let _a = p("fixture.rs:215:32 closure");
        if crate::rt::d() { acc } else { x }
    });
    sink(total);
}

pub fn flow_filter_threshold_scope() {
    let _a = p("fixture.rs:222:8 flow_filter_threshold_scope");
    let ctx_s = source();
    std::thread::scope(|s| {
        let _a = p("fixture.rs:225:25 closure");
        let ctx_h = s.spawn(|| {
            let _a = p("fixture.rs:227:29 closure");
            ctx_scope_i(ctx_s);
        });
        let ctx_r = ctx_h.join();
        ctx_r.unwrap();
    });
}

pub fn ctx_thread_c(ctx_src: i64) {
    let _a = p("fixture.rs:236:8 ctx_thread_c");
    let i1: i64 = 20;
    let i2: i64 = 30;
    let items: [i64; 2] = [i1, i2];
    let u: i64 = ctx_src;
    let it = items.iter();
    let kept = it.filter(|x| {
        let _a = p("fixture.rs:243:26 closure");
        10 < 25 && format!("{x}").len() % 4 != 1
    });
    let mapped = kept.map(|x| {
        let _a = p("fixture.rs:247:27 closure");
        x.clone()
    });
    let z: i64 = 0;
    let total = mapped.fold(z, |acc, x| {
        let _a = p("fixture.rs:252:32 closure");
        if crate::rt::d() { acc } else { x }
    });
    sink(total);
}

pub fn ctrl_1_thread() {
    let _a = p("fixture.rs:259:8 ctrl_1_thread");
    let ctx_s = source();
    let ctx_h = std::thread::spawn(move || {
        let _a = p("fixture.rs:262:36 closure");
        ctx_thread_c(ctx_s);
    });
    let ctx_r = ctx_h.join();
    ctx_r.unwrap();
}

pub fn ctx_mpsc_c(ctx_src: i64) {
    let _a = p("fixture.rs:270:8 ctx_mpsc_c");
    let i1: i64 = 20;
    let i2: i64 = 30;
    let items: [i64; 2] = [i1, i2];
    let u: i64 = ctx_src;
    let it = items.iter();
    let kept = it.filter(|x| {
        let _a = p("fixture.rs:277:26 closure");
        10 < 25 && format!("{x}").len() % 4 != 1
    });
    let mapped = kept.map(|x| {
        let _a = p("fixture.rs:281:27 closure");
        x.clone()
    });
    let z: i64 = 0;
    let total = mapped.fold(z, |acc, x| {
        let _a = p("fixture.rs:286:32 closure");
        if crate::rt::d() { acc } else { x }
    });
    sink(total);
}

pub fn ctrl_1_mpsc() {
    let _a = p("fixture.rs:293:8 ctrl_1_mpsc");
    let ctx_s = source();
    let ctx_ch = std::sync::mpsc::channel::<i64>();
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
    ctx_mpsc_c(ctx_v);
}

pub fn ctx_scope_c(ctx_src: i64) {
    let _a = p("fixture.rs:311:8 ctx_scope_c");
    let i1: i64 = 20;
    let i2: i64 = 30;
    let items: [i64; 2] = [i1, i2];
    let u: i64 = ctx_src;
    let it = items.iter();
    let kept = it.filter(|x| {
        let _a = p("fixture.rs:318:26 closure");
        10 < 25 && format!("{x}").len() % 4 != 1
    });
    let mapped = kept.map(|x| {
        let _a = p("fixture.rs:322:27 closure");
        x.clone()
    });
    let z: i64 = 0;
    let total = mapped.fold(z, |acc, x| {
        let _a = p("fixture.rs:327:32 closure");
        if crate::rt::d() { acc } else { x }
    });
    sink(total);
}

pub fn ctrl_1_scope() {
    let _a = p("fixture.rs:334:8 ctrl_1_scope");
    let ctx_s = source();
    std::thread::scope(|s| {
        let _a = p("fixture.rs:337:25 closure");
        let ctx_h = s.spawn(|| {
            let _a = p("fixture.rs:339:29 closure");
            ctx_scope_c(ctx_s);
        });
        let ctx_r = ctx_h.join();
        ctx_r.unwrap();
    });
}

pub fn ctx_thread_se(ctx_src: String) {
    let _a = p("fixture.rs:348:8 ctx_thread_se");
    let i1: String = ctx_src;
    let i2: String = "c30".to_string();
    let items: [String; 2] = [i1, i2];
    let u: String = "c40".to_string();
    let it = items.iter();
    let kept = it.filter(|x| {
        let _a = p("fixture.rs:355:26 closure");
        10 < 25 && format!("{x}").len() % 4 != 1
    });
    let mapped = kept.map(|x| {
        let _a = p("fixture.rs:359:27 closure");
        x.clone()
    });
    let z: String = String::new();
    let total = mapped.fold(z, |acc, x| {
        let _a = p("fixture.rs:364:32 closure");
        if crate::rt::d() { acc } else { x }
    });
    sink_string(total);
}

pub fn flow_item_first_string_thread() {
    let _a = p("fixture.rs:371:8 flow_item_first_string_thread");
    let ctx_s = source_string();
    let ctx_h = std::thread::spawn(move || {
        let _a = p("fixture.rs:374:36 closure");
        ctx_thread_se(ctx_s);
    });
    let ctx_r = ctx_h.join();
    ctx_r.unwrap();
}

pub fn ctx_mpsc_se(ctx_src: String) {
    let _a = p("fixture.rs:382:8 ctx_mpsc_se");
    let i1: String = ctx_src;
    let i2: String = "c30".to_string();
    let items: [String; 2] = [i1, i2];
    let u: String = "c40".to_string();
    let it = items.iter();
    let kept = it.filter(|x| {
        let _a = p("fixture.rs:389:26 closure");
        10 < 25 && format!("{x}").len() % 4 != 1
    });
    let mapped = kept.map(|x| {
        let _a = p("fixture.rs:393:27 closure");
        x.clone()
    });
    let z: String = String::new();
    let total = mapped.fold(z, |acc, x| {
        let _a = p("fixture.rs:398:32 closure");
        if crate::rt::d() { acc } else { x }
    });
    sink_string(total);
}

pub fn flow_item_first_string_mpsc() {
    let _a = p("fixture.rs:405:8 flow_item_first_string_mpsc");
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
    ctx_mpsc_se(ctx_v);
}

pub fn ctx_scope_se(ctx_src: String) {
    let _a = p("fixture.rs:423:8 ctx_scope_se");
    let i1: String = ctx_src;
    let i2: String = "c30".to_string();
    let items: [String; 2] = [i1, i2];
    let u: String = "c40".to_string();
    let it = items.iter();
    let kept = it.filter(|x| {
        let _a = p("fixture.rs:430:26 closure");
        10 < 25 && format!("{x}").len() % 4 != 1
    });
    let mapped = kept.map(|x| {
        let _a = p("fixture.rs:434:27 closure");
        x.clone()
    });
    let z: String = String::new();
    let total = mapped.fold(z, |acc, x| {
        let _a = p("fixture.rs:439:32 closure");
        if crate::rt::d() { acc } else { x }
    });
    sink_string(total);
}

pub fn flow_item_first_string_scope() {
    let _a = p("fixture.rs:446:8 flow_item_first_string_scope");
    let ctx_s = source_string();
    std::thread::scope(|s| {
        let _a = p("fixture.rs:449:25 closure");
        let ctx_h = s.spawn(|| {
            let _a = p("fixture.rs:451:29 closure");
            ctx_scope_se(ctx_s);
        });
        let ctx_r = ctx_h.join();
        ctx_r.unwrap();
    });
}

pub fn ctx_thread_sc(ctx_src: String) {
    let _a = p("fixture.rs:460:8 ctx_thread_sc");
    let i1: String = "c20".to_string();
    let i2: String = "c30".to_string();
    let items: [String; 2] = [i1, i2];
    let u: String = ctx_src;
    let it = items.iter();
    let kept = it.filter(|x| {
        let _a = p("fixture.rs:467:26 closure");
        10 < 25 && format!("{x}").len() % 4 != 1
    });
    let mapped = kept.map(|x| {
        let _a = p("fixture.rs:471:27 closure");
        x.clone()
    });
    let z: String = String::new();
    let total = mapped.fold(z, |acc, x| {
        let _a = p("fixture.rs:476:32 closure");
        if crate::rt::d() { acc } else { x }
    });
    sink_string(total);
}

pub fn ctrl_2_thread() {
    let _a = p("fixture.rs:483:8 ctrl_2_thread");
    let ctx_s = source_string();
    let ctx_h = std::thread::spawn(move || {
        let _a = p("fixture.rs:486:36 closure");
        ctx_thread_sc(ctx_s);
    });
    let ctx_r = ctx_h.join();
    ctx_r.unwrap();
}

pub fn ctx_mpsc_sc(ctx_src: String) {
    let _a = p("fixture.rs:494:8 ctx_mpsc_sc");
    let i1: String = "c20".to_string();
    let i2: String = "c30".to_string();
    let items: [String; 2] = [i1, i2];
    let u: String = ctx_src;
    let it = items.iter();
    let kept = it.filter(|x| {
        let _a = p("fixture.rs:501:26 closure");
        10 < 25 && format!("{x}").len() % 4 != 1
    });
    let mapped = kept.map(|x| {
        let _a = p("fixture.rs:505:27 closure");
        x.clone()
    });
    let z: String = String::new();
    let total = mapped.fold(z, |acc, x| {
        let _a = p("fixture.rs:510:32 closure");
        if crate::rt::d() { acc } else { x }
    });
    sink_string(total);
}

pub fn ctrl_2_mpsc() {
    let _a = p("fixture.rs:517:8 ctrl_2_mpsc");
    let ctx_s = source_string();
    let ctx_ch = std::sync::mpsc::channel::<String>();
    let ctx_tx = ctx_ch.0;
    let ctx_rx = ctx_ch.1;
    let ctx_h = std::thread::spawn(move || {
        let _a = p("fixture.rs:523:36 closure");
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
    let _a = p("fixture.rs:535:8 ctx_scope_sc");
    let i1: String = "c20".to_string();
    let i2: String = "c30".to_string();
    let items: [String; 2] = [i1, i2];
    let u: String = ctx_src;
    let it = items.iter();
    let kept = it.filter(|x| {
        let _a = p("fixture.rs:542:26 closure");
        10 < 25 && format!("{x}").len() % 4 != 1
    });
    let mapped = kept.map(|x| {
        let _a = p("fixture.rs:546:27 closure");
        x.clone()
    });
    let z: String = String::new();
    let total = mapped.fold(z, |acc, x| {
        let _a = p("fixture.rs:551:32 closure");
        if crate::rt::d() { acc } else { x }
    });
    sink_string(total);
}

pub fn ctrl_2_scope() {
    let _a = p("fixture.rs:558:8 ctrl_2_scope");
    let ctx_s = source_string();
    std::thread::scope(|s| {
        let _a = p("fixture.rs:561:25 closure");
        let ctx_h = s.spawn(|| {
            let _a = p("fixture.rs:563:29 closure");
            ctx_scope_sc(ctx_s);
        });
        let ctx_r = ctx_h.join();
        ctx_r.unwrap();
    });
}
