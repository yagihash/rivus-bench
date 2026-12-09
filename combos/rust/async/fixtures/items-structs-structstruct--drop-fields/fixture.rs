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
    struct FlPair {
        a: FlD,
        b: FlD,
    }
    let u: i64 = 30;
    let x = FlD { v: 20 };
    let y = FlD { v: ctx_src };
    let pair = FlPair { b: x, a: y };
}

pub fn flow_field_first_thread() {
    let _a = p("fixture.rs:32:8 flow_field_first_thread");
    let ctx_s = source();
    let ctx_h = std::thread::spawn(move || {
        let _a = p("fixture.rs:35:36 closure");
        ctx_thread_i(ctx_s);
    });
    let ctx_r = ctx_h.join();
    ctx_r.unwrap();
}

pub fn ctx_mpsc_i(ctx_src: i64) {
    let _a = p("fixture.rs:43:8 ctx_mpsc_i");
    struct FlD { v: i64 }
    impl Drop for FlD {
        fn drop(&mut self) {
            let _a = p("fixture.rs:47:12 drop");
            let v = self.v.clone();
            sink(v);
        }
    }
    struct FlPair {
        a: FlD,
        b: FlD,
    }
    let u: i64 = 30;
    let x = FlD { v: 20 };
    let y = FlD { v: ctx_src };
    let pair = FlPair { b: x, a: y };
}

pub fn flow_field_first_mpsc() {
    let _a = p("fixture.rs:63:8 flow_field_first_mpsc");
    let ctx_s = source();
    let ctx_ch = std::sync::mpsc::channel::<i64>();
    let ctx_tx = ctx_ch.0;
    let ctx_rx = ctx_ch.1;
    let ctx_h = std::thread::spawn(move || {
        let _a = p("fixture.rs:69:36 closure");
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
    let _a = p("fixture.rs:81:8 ctx_scope_i");
    struct FlD { v: i64 }
    impl Drop for FlD {
        fn drop(&mut self) {
            let _a = p("fixture.rs:85:12 drop");
            let v = self.v.clone();
            sink(v);
        }
    }
    struct FlPair {
        a: FlD,
        b: FlD,
    }
    let u: i64 = 30;
    let x = FlD { v: 20 };
    let y = FlD { v: ctx_src };
    let pair = FlPair { b: x, a: y };
}

pub fn flow_field_first_scope() {
    let _a = p("fixture.rs:101:8 flow_field_first_scope");
    let ctx_s = source();
    std::thread::scope(|s| {
        let _a = p("fixture.rs:104:25 closure");
        let ctx_h = s.spawn(|| {
            let _a = p("fixture.rs:106:29 closure");
            ctx_scope_i(ctx_s);
        });
        let ctx_r = ctx_h.join();
        ctx_r.unwrap();
    });
}

pub fn ctx_thread_c(ctx_src: i64) {
    let _a = p("fixture.rs:115:8 ctx_thread_c");
    struct FlD { v: i64 }
    impl Drop for FlD {
        fn drop(&mut self) {
            let _a = p("fixture.rs:119:12 drop");
            let v = self.v.clone();
            sink(v);
        }
    }
    struct FlPair {
        a: FlD,
        b: FlD,
    }
    let u: i64 = ctx_src;
    let x = FlD { v: 20 };
    let y = FlD { v: 10 };
    let pair = FlPair { b: x, a: y };
}

pub fn ctrl_1_thread() {
    let _a = p("fixture.rs:135:8 ctrl_1_thread");
    let ctx_s = source();
    let ctx_h = std::thread::spawn(move || {
        let _a = p("fixture.rs:138:36 closure");
        ctx_thread_c(ctx_s);
    });
    let ctx_r = ctx_h.join();
    ctx_r.unwrap();
}

pub fn ctx_mpsc_c(ctx_src: i64) {
    let _a = p("fixture.rs:146:8 ctx_mpsc_c");
    struct FlD { v: i64 }
    impl Drop for FlD {
        fn drop(&mut self) {
            let _a = p("fixture.rs:150:12 drop");
            let v = self.v.clone();
            sink(v);
        }
    }
    struct FlPair {
        a: FlD,
        b: FlD,
    }
    let u: i64 = ctx_src;
    let x = FlD { v: 20 };
    let y = FlD { v: 10 };
    let pair = FlPair { b: x, a: y };
}

pub fn ctrl_1_mpsc() {
    let _a = p("fixture.rs:166:8 ctrl_1_mpsc");
    let ctx_s = source();
    let ctx_ch = std::sync::mpsc::channel::<i64>();
    let ctx_tx = ctx_ch.0;
    let ctx_rx = ctx_ch.1;
    let ctx_h = std::thread::spawn(move || {
        let _a = p("fixture.rs:172:36 closure");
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
    let _a = p("fixture.rs:184:8 ctx_scope_c");
    struct FlD { v: i64 }
    impl Drop for FlD {
        fn drop(&mut self) {
            let _a = p("fixture.rs:188:12 drop");
            let v = self.v.clone();
            sink(v);
        }
    }
    struct FlPair {
        a: FlD,
        b: FlD,
    }
    let u: i64 = ctx_src;
    let x = FlD { v: 20 };
    let y = FlD { v: 10 };
    let pair = FlPair { b: x, a: y };
}

pub fn ctrl_1_scope() {
    let _a = p("fixture.rs:204:8 ctrl_1_scope");
    let ctx_s = source();
    std::thread::scope(|s| {
        let _a = p("fixture.rs:207:25 closure");
        let ctx_h = s.spawn(|| {
            let _a = p("fixture.rs:209:29 closure");
            ctx_scope_c(ctx_s);
        });
        let ctx_r = ctx_h.join();
        ctx_r.unwrap();
    });
}

pub fn ctx_thread_si(ctx_src: String) {
    let _a = p("fixture.rs:218:8 ctx_thread_si");
    struct FlD { v: String }
    impl Drop for FlD {
        fn drop(&mut self) {
            let _a = p("fixture.rs:222:12 drop");
            let v = self.v.clone();
            sink_string(v);
        }
    }
    struct FlPair {
        a: FlD,
        b: FlD,
    }
    let u: String = "c30".to_string();
    let x = FlD { v: "c20".to_string() };
    let y = FlD { v: ctx_src };
    let pair = FlPair { b: x, a: y };
}

pub fn flow_field_first_string_thread() {
    let _a = p("fixture.rs:238:8 flow_field_first_string_thread");
    let ctx_s = source_string();
    let ctx_h = std::thread::spawn(move || {
        let _a = p("fixture.rs:241:36 closure");
        ctx_thread_si(ctx_s);
    });
    let ctx_r = ctx_h.join();
    ctx_r.unwrap();
}

pub fn ctx_mpsc_si(ctx_src: String) {
    let _a = p("fixture.rs:249:8 ctx_mpsc_si");
    struct FlD { v: String }
    impl Drop for FlD {
        fn drop(&mut self) {
            let _a = p("fixture.rs:253:12 drop");
            let v = self.v.clone();
            sink_string(v);
        }
    }
    struct FlPair {
        a: FlD,
        b: FlD,
    }
    let u: String = "c30".to_string();
    let x = FlD { v: "c20".to_string() };
    let y = FlD { v: ctx_src };
    let pair = FlPair { b: x, a: y };
}

pub fn flow_field_first_string_mpsc() {
    let _a = p("fixture.rs:269:8 flow_field_first_string_mpsc");
    let ctx_s = source_string();
    let ctx_ch = std::sync::mpsc::channel::<String>();
    let ctx_tx = ctx_ch.0;
    let ctx_rx = ctx_ch.1;
    let ctx_h = std::thread::spawn(move || {
        let _a = p("fixture.rs:275:36 closure");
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
    let _a = p("fixture.rs:287:8 ctx_scope_si");
    struct FlD { v: String }
    impl Drop for FlD {
        fn drop(&mut self) {
            let _a = p("fixture.rs:291:12 drop");
            let v = self.v.clone();
            sink_string(v);
        }
    }
    struct FlPair {
        a: FlD,
        b: FlD,
    }
    let u: String = "c30".to_string();
    let x = FlD { v: "c20".to_string() };
    let y = FlD { v: ctx_src };
    let pair = FlPair { b: x, a: y };
}

pub fn flow_field_first_string_scope() {
    let _a = p("fixture.rs:307:8 flow_field_first_string_scope");
    let ctx_s = source_string();
    std::thread::scope(|s| {
        let _a = p("fixture.rs:310:25 closure");
        let ctx_h = s.spawn(|| {
            let _a = p("fixture.rs:312:29 closure");
            ctx_scope_si(ctx_s);
        });
        let ctx_r = ctx_h.join();
        ctx_r.unwrap();
    });
}

pub fn ctx_thread_sc(ctx_src: String) {
    let _a = p("fixture.rs:321:8 ctx_thread_sc");
    struct FlD { v: String }
    impl Drop for FlD {
        fn drop(&mut self) {
            let _a = p("fixture.rs:325:12 drop");
            let v = self.v.clone();
            sink_string(v);
        }
    }
    struct FlPair {
        a: FlD,
        b: FlD,
    }
    let u: String = ctx_src;
    let x = FlD { v: "c20".to_string() };
    let y = FlD { v: "c10".to_string() };
    let pair = FlPair { b: x, a: y };
}

pub fn ctrl_2_thread() {
    let _a = p("fixture.rs:341:8 ctrl_2_thread");
    let ctx_s = source_string();
    let ctx_h = std::thread::spawn(move || {
        let _a = p("fixture.rs:344:36 closure");
        ctx_thread_sc(ctx_s);
    });
    let ctx_r = ctx_h.join();
    ctx_r.unwrap();
}

pub fn ctx_mpsc_sc(ctx_src: String) {
    let _a = p("fixture.rs:352:8 ctx_mpsc_sc");
    struct FlD { v: String }
    impl Drop for FlD {
        fn drop(&mut self) {
            let _a = p("fixture.rs:356:12 drop");
            let v = self.v.clone();
            sink_string(v);
        }
    }
    struct FlPair {
        a: FlD,
        b: FlD,
    }
    let u: String = ctx_src;
    let x = FlD { v: "c20".to_string() };
    let y = FlD { v: "c10".to_string() };
    let pair = FlPair { b: x, a: y };
}

pub fn ctrl_2_mpsc() {
    let _a = p("fixture.rs:372:8 ctrl_2_mpsc");
    let ctx_s = source_string();
    let ctx_ch = std::sync::mpsc::channel::<String>();
    let ctx_tx = ctx_ch.0;
    let ctx_rx = ctx_ch.1;
    let ctx_h = std::thread::spawn(move || {
        let _a = p("fixture.rs:378:36 closure");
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
    let _a = p("fixture.rs:390:8 ctx_scope_sc");
    struct FlD { v: String }
    impl Drop for FlD {
        fn drop(&mut self) {
            let _a = p("fixture.rs:394:12 drop");
            let v = self.v.clone();
            sink_string(v);
        }
    }
    struct FlPair {
        a: FlD,
        b: FlD,
    }
    let u: String = ctx_src;
    let x = FlD { v: "c20".to_string() };
    let y = FlD { v: "c10".to_string() };
    let pair = FlPair { b: x, a: y };
}

pub fn ctrl_2_scope() {
    let _a = p("fixture.rs:410:8 ctrl_2_scope");
    let ctx_s = source_string();
    std::thread::scope(|s| {
        let _a = p("fixture.rs:413:25 closure");
        let ctx_h = s.spawn(|| {
            let _a = p("fixture.rs:415:29 closure");
            ctx_scope_sc(ctx_s);
        });
        let ctx_r = ctx_h.join();
        ctx_r.unwrap();
    });
}
