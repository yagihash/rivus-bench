use crate::rt::{p, t};

pub fn fixture() {
    let _a = p("fixture.rs:3:8 fixture");
    t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{sink, sink_string, source, source_string};

pub fn ctx_thread_i(ctx_src: i64) {
    let _a = p("fixture.rs:12:8 ctx_thread_i");
    struct FlD { v: i64 }
    impl Drop for FlD {
        fn drop(&mut self) {
            let _a = p("fixture.rs:16:12 drop");
            let v = self.v.clone();
            sink(v);
        }
    }
    struct FlPair(FlD, FlD);
    let u: i64 = 30;
    let x = FlD { v: 10 };
    let y = FlD { v: ctx_src };
    let pair = FlPair(y, x);
}

pub fn flow_field_first_thread() {
    let _a = p("fixture.rs:29:8 flow_field_first_thread");
    let ctx_s = source();
    let ctx_h = std::thread::spawn(move || {
        let _a = p("fixture.rs:32:36 closure");
        ctx_thread_i(ctx_s);
    });
    let ctx_r = ctx_h.join();
    ctx_r.unwrap();
}

pub fn ctx_mpsc_i(ctx_src: i64) {
    let _a = p("fixture.rs:40:8 ctx_mpsc_i");
    struct FlD { v: i64 }
    impl Drop for FlD {
        fn drop(&mut self) {
            let _a = p("fixture.rs:44:12 drop");
            let v = self.v.clone();
            sink(v);
        }
    }
    struct FlPair(FlD, FlD);
    let u: i64 = 30;
    let x = FlD { v: 10 };
    let y = FlD { v: ctx_src };
    let pair = FlPair(y, x);
}

pub fn flow_field_first_mpsc() {
    let _a = p("fixture.rs:57:8 flow_field_first_mpsc");
    let ctx_s = source();
    let ctx_ch = std::sync::mpsc::channel::<i64>();
    let ctx_tx = ctx_ch.0;
    let ctx_rx = ctx_ch.1;
    let ctx_h = std::thread::spawn(move || {
        let _a = p("fixture.rs:63:36 closure");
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
    let _a = p("fixture.rs:75:8 ctx_scope_i");
    struct FlD { v: i64 }
    impl Drop for FlD {
        fn drop(&mut self) {
            let _a = p("fixture.rs:79:12 drop");
            let v = self.v.clone();
            sink(v);
        }
    }
    struct FlPair(FlD, FlD);
    let u: i64 = 30;
    let x = FlD { v: 10 };
    let y = FlD { v: ctx_src };
    let pair = FlPair(y, x);
}

pub fn flow_field_first_scope() {
    let _a = p("fixture.rs:92:8 flow_field_first_scope");
    let ctx_s = source();
    std::thread::scope(|s| {
        let _a = p("fixture.rs:95:25 closure");
        let ctx_h = s.spawn(|| {
            let _a = p("fixture.rs:97:29 closure");
            ctx_scope_i(ctx_s);
        });
        let ctx_r = ctx_h.join();
        ctx_r.unwrap();
    });
}

pub fn ctx_thread_c(ctx_src: i64) {
    let _a = p("fixture.rs:106:8 ctx_thread_c");
    struct FlD { v: i64 }
    impl Drop for FlD {
        fn drop(&mut self) {
            let _a = p("fixture.rs:110:12 drop");
            let v = self.v.clone();
            sink(v);
        }
    }
    struct FlPair(FlD, FlD);
    let u: i64 = ctx_src;
    let x = FlD { v: 10 };
    let y = FlD { v: 20 };
    let pair = FlPair(y, x);
}

pub fn ctrl_1_thread() {
    let _a = p("fixture.rs:123:8 ctrl_1_thread");
    let ctx_s = source();
    let ctx_h = std::thread::spawn(move || {
        let _a = p("fixture.rs:126:36 closure");
        ctx_thread_c(ctx_s);
    });
    let ctx_r = ctx_h.join();
    ctx_r.unwrap();
}

pub fn ctx_mpsc_c(ctx_src: i64) {
    let _a = p("fixture.rs:134:8 ctx_mpsc_c");
    struct FlD { v: i64 }
    impl Drop for FlD {
        fn drop(&mut self) {
            let _a = p("fixture.rs:138:12 drop");
            let v = self.v.clone();
            sink(v);
        }
    }
    struct FlPair(FlD, FlD);
    let u: i64 = ctx_src;
    let x = FlD { v: 10 };
    let y = FlD { v: 20 };
    let pair = FlPair(y, x);
}

pub fn ctrl_1_mpsc() {
    let _a = p("fixture.rs:151:8 ctrl_1_mpsc");
    let ctx_s = source();
    let ctx_ch = std::sync::mpsc::channel::<i64>();
    let ctx_tx = ctx_ch.0;
    let ctx_rx = ctx_ch.1;
    let ctx_h = std::thread::spawn(move || {
        let _a = p("fixture.rs:157:36 closure");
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
    let _a = p("fixture.rs:169:8 ctx_scope_c");
    struct FlD { v: i64 }
    impl Drop for FlD {
        fn drop(&mut self) {
            let _a = p("fixture.rs:173:12 drop");
            let v = self.v.clone();
            sink(v);
        }
    }
    struct FlPair(FlD, FlD);
    let u: i64 = ctx_src;
    let x = FlD { v: 10 };
    let y = FlD { v: 20 };
    let pair = FlPair(y, x);
}

pub fn ctrl_1_scope() {
    let _a = p("fixture.rs:186:8 ctrl_1_scope");
    let ctx_s = source();
    std::thread::scope(|s| {
        let _a = p("fixture.rs:189:25 closure");
        let ctx_h = s.spawn(|| {
            let _a = p("fixture.rs:191:29 closure");
            ctx_scope_c(ctx_s);
        });
        let ctx_r = ctx_h.join();
        ctx_r.unwrap();
    });
}

pub fn ctx_thread_si(ctx_src: String) {
    let _a = p("fixture.rs:200:8 ctx_thread_si");
    struct FlD { v: String }
    impl Drop for FlD {
        fn drop(&mut self) {
            let _a = p("fixture.rs:204:12 drop");
            let v = self.v.clone();
            sink_string(v);
        }
    }
    struct FlPair(FlD, FlD);
    let u: String = "c30".to_string();
    let x = FlD { v: "c10".to_string() };
    let y = FlD { v: ctx_src };
    let pair = FlPair(y, x);
}

pub fn flow_field_first_string_thread() {
    let _a = p("fixture.rs:217:8 flow_field_first_string_thread");
    let ctx_s = source_string();
    let ctx_h = std::thread::spawn(move || {
        let _a = p("fixture.rs:220:36 closure");
        ctx_thread_si(ctx_s);
    });
    let ctx_r = ctx_h.join();
    ctx_r.unwrap();
}

pub fn ctx_mpsc_si(ctx_src: String) {
    let _a = p("fixture.rs:228:8 ctx_mpsc_si");
    struct FlD { v: String }
    impl Drop for FlD {
        fn drop(&mut self) {
            let _a = p("fixture.rs:232:12 drop");
            let v = self.v.clone();
            sink_string(v);
        }
    }
    struct FlPair(FlD, FlD);
    let u: String = "c30".to_string();
    let x = FlD { v: "c10".to_string() };
    let y = FlD { v: ctx_src };
    let pair = FlPair(y, x);
}

pub fn flow_field_first_string_mpsc() {
    let _a = p("fixture.rs:245:8 flow_field_first_string_mpsc");
    let ctx_s = source_string();
    let ctx_ch = std::sync::mpsc::channel::<String>();
    let ctx_tx = ctx_ch.0;
    let ctx_rx = ctx_ch.1;
    let ctx_h = std::thread::spawn(move || {
        let _a = p("fixture.rs:251:36 closure");
        let ctx_sent = ctx_tx.send(ctx_s);
        ctx_sent.unwrap();
    });
    let ctx_got = ctx_rx.recv();
    let ctx_v = ctx_got.unwrap();
    let ctx_r = ctx_h.join();
    ctx_r.unwrap();
    ctx_mpsc_si(ctx_v);
}

pub fn ctx_scope_si(ctx_src: String) {
    let _a = p("fixture.rs:263:8 ctx_scope_si");
    struct FlD { v: String }
    impl Drop for FlD {
        fn drop(&mut self) {
            let _a = p("fixture.rs:267:12 drop");
            let v = self.v.clone();
            sink_string(v);
        }
    }
    struct FlPair(FlD, FlD);
    let u: String = "c30".to_string();
    let x = FlD { v: "c10".to_string() };
    let y = FlD { v: ctx_src };
    let pair = FlPair(y, x);
}

pub fn flow_field_first_string_scope() {
    let _a = p("fixture.rs:280:8 flow_field_first_string_scope");
    let ctx_s = source_string();
    std::thread::scope(|s| {
        let _a = p("fixture.rs:283:25 closure");
        let ctx_h = s.spawn(|| {
            let _a = p("fixture.rs:285:29 closure");
            ctx_scope_si(ctx_s);
        });
        let ctx_r = ctx_h.join();
        ctx_r.unwrap();
    });
}

pub fn ctx_thread_sc(ctx_src: String) {
    let _a = p("fixture.rs:294:8 ctx_thread_sc");
    struct FlD { v: String }
    impl Drop for FlD {
        fn drop(&mut self) {
            let _a = p("fixture.rs:298:12 drop");
            let v = self.v.clone();
            sink_string(v);
        }
    }
    struct FlPair(FlD, FlD);
    let u: String = ctx_src;
    let x = FlD { v: "c10".to_string() };
    let y = FlD { v: "c20".to_string() };
    let pair = FlPair(y, x);
}

pub fn ctrl_2_thread() {
    let _a = p("fixture.rs:311:8 ctrl_2_thread");
    let ctx_s = source_string();
    let ctx_h = std::thread::spawn(move || {
        let _a = p("fixture.rs:314:36 closure");
        ctx_thread_sc(ctx_s);
    });
    let ctx_r = ctx_h.join();
    ctx_r.unwrap();
}

pub fn ctx_mpsc_sc(ctx_src: String) {
    let _a = p("fixture.rs:322:8 ctx_mpsc_sc");
    struct FlD { v: String }
    impl Drop for FlD {
        fn drop(&mut self) {
            let _a = p("fixture.rs:326:12 drop");
            let v = self.v.clone();
            sink_string(v);
        }
    }
    struct FlPair(FlD, FlD);
    let u: String = ctx_src;
    let x = FlD { v: "c10".to_string() };
    let y = FlD { v: "c20".to_string() };
    let pair = FlPair(y, x);
}

pub fn ctrl_2_mpsc() {
    let _a = p("fixture.rs:339:8 ctrl_2_mpsc");
    let ctx_s = source_string();
    let ctx_ch = std::sync::mpsc::channel::<String>();
    let ctx_tx = ctx_ch.0;
    let ctx_rx = ctx_ch.1;
    let ctx_h = std::thread::spawn(move || {
        let _a = p("fixture.rs:345:36 closure");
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
    let _a = p("fixture.rs:357:8 ctx_scope_sc");
    struct FlD { v: String }
    impl Drop for FlD {
        fn drop(&mut self) {
            let _a = p("fixture.rs:361:12 drop");
            let v = self.v.clone();
            sink_string(v);
        }
    }
    struct FlPair(FlD, FlD);
    let u: String = ctx_src;
    let x = FlD { v: "c10".to_string() };
    let y = FlD { v: "c20".to_string() };
    let pair = FlPair(y, x);
}

pub fn ctrl_2_scope() {
    let _a = p("fixture.rs:374:8 ctrl_2_scope");
    let ctx_s = source_string();
    std::thread::scope(|s| {
        let _a = p("fixture.rs:377:25 closure");
        let ctx_h = s.spawn(|| {
            let _a = p("fixture.rs:379:29 closure");
            ctx_scope_sc(ctx_s);
        });
        let ctx_r = ctx_h.join();
        ctx_r.unwrap();
    });
}
