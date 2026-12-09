use crate::rt::{p, t};

pub fn fixture() {
    let _a = p("fixture.rs:3:8 fixture");
    t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{sink, sink_string, source, source_string};

pub fn ctx_thread_i(ctx_src: i64) {
    let _a = p("fixture.rs:12:8 ctx_thread_i");
    fn fl_diverge() -> ! {
        let _a = p("fixture.rs:14:8 fl_diverge");
        panic!("fl_diverge");
    }
    struct FlD { v: i64 }
    impl Drop for FlD {
        fn drop(&mut self) {
            let _a = p("fixture.rs:20:12 drop");
            let v = self.v.clone();
            sink(v);
        }
    }
    let u: i64 = 20;
    let x = FlD { v: ctx_src };
    fl_diverge();
}

pub fn flow_unwind_drop_thread() {
    let _a = p("fixture.rs:31:8 flow_unwind_drop_thread");
    let ctx_s = source();
    let ctx_h = std::thread::spawn(move || {
        let _a = p("fixture.rs:34:36 closure");
        ctx_thread_i(ctx_s);
    });
    let ctx_r = ctx_h.join();
    ctx_r.unwrap();
}

pub fn ctx_mpsc_i(ctx_src: i64) {
    let _a = p("fixture.rs:42:8 ctx_mpsc_i");
    fn fl_diverge() -> ! {
        let _a = p("fixture.rs:44:8 fl_diverge");
        panic!("fl_diverge");
    }
    struct FlD { v: i64 }
    impl Drop for FlD {
        fn drop(&mut self) {
            let _a = p("fixture.rs:50:12 drop");
            let v = self.v.clone();
            sink(v);
        }
    }
    let u: i64 = 20;
    let x = FlD { v: ctx_src };
    fl_diverge();
}

pub fn flow_unwind_drop_mpsc() {
    let _a = p("fixture.rs:61:8 flow_unwind_drop_mpsc");
    let ctx_s = source();
    let ctx_ch = std::sync::mpsc::channel::<i64>();
    let ctx_tx = ctx_ch.0;
    let ctx_rx = ctx_ch.1;
    let ctx_h = std::thread::spawn(move || {
        let _a = p("fixture.rs:67:36 closure");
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
    let _a = p("fixture.rs:79:8 ctx_scope_i");
    fn fl_diverge() -> ! {
        let _a = p("fixture.rs:81:8 fl_diverge");
        panic!("fl_diverge");
    }
    struct FlD { v: i64 }
    impl Drop for FlD {
        fn drop(&mut self) {
            let _a = p("fixture.rs:87:12 drop");
            let v = self.v.clone();
            sink(v);
        }
    }
    let u: i64 = 20;
    let x = FlD { v: ctx_src };
    fl_diverge();
}

pub fn flow_unwind_drop_scope() {
    let _a = p("fixture.rs:98:8 flow_unwind_drop_scope");
    let ctx_s = source();
    std::thread::scope(|s| {
        let _a = p("fixture.rs:101:25 closure");
        let ctx_h = s.spawn(|| {
            let _a = p("fixture.rs:103:29 closure");
            ctx_scope_i(ctx_s);
        });
        let ctx_r = ctx_h.join();
        ctx_r.unwrap();
    });
}

pub fn ctx_thread_c(ctx_src: i64) {
    let _a = p("fixture.rs:112:8 ctx_thread_c");
    fn fl_diverge() -> ! {
        let _a = p("fixture.rs:114:8 fl_diverge");
        panic!("fl_diverge");
    }
    struct FlD { v: i64 }
    impl Drop for FlD {
        fn drop(&mut self) {
            let _a = p("fixture.rs:120:12 drop");
            let v = self.v.clone();
            sink(v);
        }
    }
    let u: i64 = ctx_src;
    let x = FlD { v: 10 };
    fl_diverge();
}

pub fn ctrl_1_thread() {
    let _a = p("fixture.rs:131:8 ctrl_1_thread");
    let ctx_s = source();
    let ctx_h = std::thread::spawn(move || {
        let _a = p("fixture.rs:134:36 closure");
        ctx_thread_c(ctx_s);
    });
    let ctx_r = ctx_h.join();
    ctx_r.unwrap();
}

pub fn ctx_mpsc_c(ctx_src: i64) {
    let _a = p("fixture.rs:142:8 ctx_mpsc_c");
    fn fl_diverge() -> ! {
        let _a = p("fixture.rs:144:8 fl_diverge");
        panic!("fl_diverge");
    }
    struct FlD { v: i64 }
    impl Drop for FlD {
        fn drop(&mut self) {
            let _a = p("fixture.rs:150:12 drop");
            let v = self.v.clone();
            sink(v);
        }
    }
    let u: i64 = ctx_src;
    let x = FlD { v: 10 };
    fl_diverge();
}

pub fn ctrl_1_mpsc() {
    let _a = p("fixture.rs:161:8 ctrl_1_mpsc");
    let ctx_s = source();
    let ctx_ch = std::sync::mpsc::channel::<i64>();
    let ctx_tx = ctx_ch.0;
    let ctx_rx = ctx_ch.1;
    let ctx_h = std::thread::spawn(move || {
        let _a = p("fixture.rs:167:36 closure");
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
    let _a = p("fixture.rs:179:8 ctx_scope_c");
    fn fl_diverge() -> ! {
        let _a = p("fixture.rs:181:8 fl_diverge");
        panic!("fl_diverge");
    }
    struct FlD { v: i64 }
    impl Drop for FlD {
        fn drop(&mut self) {
            let _a = p("fixture.rs:187:12 drop");
            let v = self.v.clone();
            sink(v);
        }
    }
    let u: i64 = ctx_src;
    let x = FlD { v: 10 };
    fl_diverge();
}

pub fn ctrl_1_scope() {
    let _a = p("fixture.rs:198:8 ctrl_1_scope");
    let ctx_s = source();
    std::thread::scope(|s| {
        let _a = p("fixture.rs:201:25 closure");
        let ctx_h = s.spawn(|| {
            let _a = p("fixture.rs:203:29 closure");
            ctx_scope_c(ctx_s);
        });
        let ctx_r = ctx_h.join();
        ctx_r.unwrap();
    });
}

pub fn ctx_thread_si(ctx_src: String) {
    let _a = p("fixture.rs:212:8 ctx_thread_si");
    fn fl_diverge() -> ! {
        let _a = p("fixture.rs:214:8 fl_diverge");
        panic!("fl_diverge");
    }
    struct FlD { v: String }
    impl Drop for FlD {
        fn drop(&mut self) {
            let _a = p("fixture.rs:220:12 drop");
            let v = self.v.clone();
            sink_string(v);
        }
    }
    let u: String = "c20".to_string();
    let x = FlD { v: ctx_src };
    fl_diverge();
}

pub fn flow_unwind_drop_string_thread() {
    let _a = p("fixture.rs:231:8 flow_unwind_drop_string_thread");
    let ctx_s = source_string();
    let ctx_h = std::thread::spawn(move || {
        let _a = p("fixture.rs:234:36 closure");
        ctx_thread_si(ctx_s);
    });
    let ctx_r = ctx_h.join();
    ctx_r.unwrap();
}

pub fn ctx_mpsc_si(ctx_src: String) {
    let _a = p("fixture.rs:242:8 ctx_mpsc_si");
    fn fl_diverge() -> ! {
        let _a = p("fixture.rs:244:8 fl_diverge");
        panic!("fl_diverge");
    }
    struct FlD { v: String }
    impl Drop for FlD {
        fn drop(&mut self) {
            let _a = p("fixture.rs:250:12 drop");
            let v = self.v.clone();
            sink_string(v);
        }
    }
    let u: String = "c20".to_string();
    let x = FlD { v: ctx_src };
    fl_diverge();
}

pub fn flow_unwind_drop_string_mpsc() {
    let _a = p("fixture.rs:261:8 flow_unwind_drop_string_mpsc");
    let ctx_s = source_string();
    let ctx_ch = std::sync::mpsc::channel::<String>();
    let ctx_tx = ctx_ch.0;
    let ctx_rx = ctx_ch.1;
    let ctx_h = std::thread::spawn(move || {
        let _a = p("fixture.rs:267:36 closure");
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
    let _a = p("fixture.rs:279:8 ctx_scope_si");
    fn fl_diverge() -> ! {
        let _a = p("fixture.rs:281:8 fl_diverge");
        panic!("fl_diverge");
    }
    struct FlD { v: String }
    impl Drop for FlD {
        fn drop(&mut self) {
            let _a = p("fixture.rs:287:12 drop");
            let v = self.v.clone();
            sink_string(v);
        }
    }
    let u: String = "c20".to_string();
    let x = FlD { v: ctx_src };
    fl_diverge();
}

pub fn flow_unwind_drop_string_scope() {
    let _a = p("fixture.rs:298:8 flow_unwind_drop_string_scope");
    let ctx_s = source_string();
    std::thread::scope(|s| {
        let _a = p("fixture.rs:301:25 closure");
        let ctx_h = s.spawn(|| {
            let _a = p("fixture.rs:303:29 closure");
            ctx_scope_si(ctx_s);
        });
        let ctx_r = ctx_h.join();
        ctx_r.unwrap();
    });
}

pub fn ctx_thread_sc(ctx_src: String) {
    let _a = p("fixture.rs:312:8 ctx_thread_sc");
    fn fl_diverge() -> ! {
        let _a = p("fixture.rs:314:8 fl_diverge");
        panic!("fl_diverge");
    }
    struct FlD { v: String }
    impl Drop for FlD {
        fn drop(&mut self) {
            let _a = p("fixture.rs:320:12 drop");
            let v = self.v.clone();
            sink_string(v);
        }
    }
    let u: String = ctx_src;
    let x = FlD { v: "c10".to_string() };
    fl_diverge();
}

pub fn ctrl_2_thread() {
    let _a = p("fixture.rs:331:8 ctrl_2_thread");
    let ctx_s = source_string();
    let ctx_h = std::thread::spawn(move || {
        let _a = p("fixture.rs:334:36 closure");
        ctx_thread_sc(ctx_s);
    });
    let ctx_r = ctx_h.join();
    ctx_r.unwrap();
}

pub fn ctx_mpsc_sc(ctx_src: String) {
    let _a = p("fixture.rs:342:8 ctx_mpsc_sc");
    fn fl_diverge() -> ! {
        let _a = p("fixture.rs:344:8 fl_diverge");
        panic!("fl_diverge");
    }
    struct FlD { v: String }
    impl Drop for FlD {
        fn drop(&mut self) {
            let _a = p("fixture.rs:350:12 drop");
            let v = self.v.clone();
            sink_string(v);
        }
    }
    let u: String = ctx_src;
    let x = FlD { v: "c10".to_string() };
    fl_diverge();
}

pub fn ctrl_2_mpsc() {
    let _a = p("fixture.rs:361:8 ctrl_2_mpsc");
    let ctx_s = source_string();
    let ctx_ch = std::sync::mpsc::channel::<String>();
    let ctx_tx = ctx_ch.0;
    let ctx_rx = ctx_ch.1;
    let ctx_h = std::thread::spawn(move || {
        let _a = p("fixture.rs:367:36 closure");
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
    let _a = p("fixture.rs:379:8 ctx_scope_sc");
    fn fl_diverge() -> ! {
        let _a = p("fixture.rs:381:8 fl_diverge");
        panic!("fl_diverge");
    }
    struct FlD { v: String }
    impl Drop for FlD {
        fn drop(&mut self) {
            let _a = p("fixture.rs:387:12 drop");
            let v = self.v.clone();
            sink_string(v);
        }
    }
    let u: String = ctx_src;
    let x = FlD { v: "c10".to_string() };
    fl_diverge();
}

pub fn ctrl_2_scope() {
    let _a = p("fixture.rs:398:8 ctrl_2_scope");
    let ctx_s = source_string();
    std::thread::scope(|s| {
        let _a = p("fixture.rs:401:25 closure");
        let ctx_h = s.spawn(|| {
            let _a = p("fixture.rs:403:29 closure");
            ctx_scope_sc(ctx_s);
        });
        let ctx_r = ctx_h.join();
        ctx_r.unwrap();
    });
}
