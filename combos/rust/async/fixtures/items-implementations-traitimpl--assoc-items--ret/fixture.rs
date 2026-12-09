use crate::rt::{p, t};

pub fn fixture() {
    let _a = p("fixture.rs:3:8 fixture");
    t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{sink, source};

pub fn ctx_thread_e(ctx_src: i64) -> i64 {
    let _a = p("fixture.rs:12:8 ctx_thread_e");
    trait FlT {
        type Out;
        const K: i64;
        fn fl_get(&self) -> Self::Out;
    }
    struct FlCell<T> { v: T }
    impl FlT for FlCell<i64> {
        type Out = i64;
        const K: i64 = 3;
        fn fl_get(&self) -> i64 { self.v + Self::K }
    }
    impl FlT for FlCell<String> {
        type Out = String;
        const K: i64 = 3;
        fn fl_get(&self) -> String {
            let _a = p("fixture.rs:28:12 FlCell::fl_get");
            format!("{}{}", self.v, Self::K)
        }
    }
    let c = FlCell { v: ctx_src };
    let u: i64 = 20;
    let r = c.fl_get();
    r
}

pub fn flow_receiver_thread() {
    let _a = p("fixture.rs:39:8 flow_receiver_thread");
    let ctx_s = source();
    let ctx_h = std::thread::spawn(move || -> i64 {
        let _a = p("fixture.rs:42:36 closure");
        ctx_thread_e(ctx_s)
    });
    let ctx_j = ctx_h.join();
    let ctx_r = ctx_j.unwrap();
    sink(ctx_r);
}

pub fn ctx_mpsc_e(ctx_src: i64) -> i64 {
    let _a = p("fixture.rs:51:8 ctx_mpsc_e");
    trait FlT {
        type Out;
        const K: i64;
        fn fl_get(&self) -> Self::Out;
    }
    struct FlCell<T> { v: T }
    impl FlT for FlCell<i64> {
        type Out = i64;
        const K: i64 = 3;
        fn fl_get(&self) -> i64 { self.v + Self::K }
    }
    impl FlT for FlCell<String> {
        type Out = String;
        const K: i64 = 3;
        fn fl_get(&self) -> String {
            let _a = p("fixture.rs:67:12 FlCell::fl_get");
            format!("{}{}", self.v, Self::K)
        }
    }
    let c = FlCell { v: ctx_src };
    let u: i64 = 20;
    let r = c.fl_get();
    r
}

pub fn flow_receiver_mpsc() {
    let _a = p("fixture.rs:78:8 flow_receiver_mpsc");
    let ctx_s = source();
    let ctx_ch = std::sync::mpsc::channel::<i64>();
    let ctx_tx = ctx_ch.0;
    let ctx_rx = ctx_ch.1;
    let ctx_h = std::thread::spawn(move || {
        let _a = p("fixture.rs:84:36 closure");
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
    let _a = p("fixture.rs:97:8 ctx_scope_e");
    trait FlT {
        type Out;
        const K: i64;
        fn fl_get(&self) -> Self::Out;
    }
    struct FlCell<T> { v: T }
    impl FlT for FlCell<i64> {
        type Out = i64;
        const K: i64 = 3;
        fn fl_get(&self) -> i64 { self.v + Self::K }
    }
    impl FlT for FlCell<String> {
        type Out = String;
        const K: i64 = 3;
        fn fl_get(&self) -> String {
            let _a = p("fixture.rs:113:12 FlCell::fl_get");
            format!("{}{}", self.v, Self::K)
        }
    }
    let c = FlCell { v: ctx_src };
    let u: i64 = 20;
    let r = c.fl_get();
    r
}

pub fn flow_receiver_scope() {
    let _a = p("fixture.rs:124:8 flow_receiver_scope");
    let ctx_s = source();
    let ctx_r = std::thread::scope(|s| -> i64 {
        let _a = p("fixture.rs:127:37 closure");
        let ctx_h = s.spawn(|| -> i64 {
            let _a = p("fixture.rs:129:29 closure");
            ctx_scope_e(ctx_s)
        });
        let ctx_j = ctx_h.join();
        ctx_j.unwrap()
    });
    sink(ctx_r);
}

pub fn ctx_thread_c(ctx_src: i64) -> i64 {
    let _a = p("fixture.rs:139:8 ctx_thread_c");
    trait FlT {
        type Out;
        const K: i64;
        fn fl_get(&self) -> Self::Out;
    }
    struct FlCell<T> { v: T }
    impl FlT for FlCell<i64> {
        type Out = i64;
        const K: i64 = 3;
        fn fl_get(&self) -> i64 { self.v + Self::K }
    }
    impl FlT for FlCell<String> {
        type Out = String;
        const K: i64 = 3;
        fn fl_get(&self) -> String {
            let _a = p("fixture.rs:155:12 FlCell::fl_get");
            format!("{}{}", self.v, Self::K)
        }
    }
    let c = FlCell { v: 10 };
    let u: i64 = ctx_src;
    let r = c.fl_get();
    r
}

pub fn ctrl_1_thread() {
    let _a = p("fixture.rs:166:8 ctrl_1_thread");
    let ctx_s = source();
    let ctx_h = std::thread::spawn(move || -> i64 {
        let _a = p("fixture.rs:169:36 closure");
        ctx_thread_c(ctx_s)
    });
    let ctx_j = ctx_h.join();
    let ctx_r = ctx_j.unwrap();
    sink(ctx_r);
}

pub fn ctx_mpsc_c(ctx_src: i64) -> i64 {
    let _a = p("fixture.rs:178:8 ctx_mpsc_c");
    trait FlT {
        type Out;
        const K: i64;
        fn fl_get(&self) -> Self::Out;
    }
    struct FlCell<T> { v: T }
    impl FlT for FlCell<i64> {
        type Out = i64;
        const K: i64 = 3;
        fn fl_get(&self) -> i64 { self.v + Self::K }
    }
    impl FlT for FlCell<String> {
        type Out = String;
        const K: i64 = 3;
        fn fl_get(&self) -> String {
            let _a = p("fixture.rs:194:12 FlCell::fl_get");
            format!("{}{}", self.v, Self::K)
        }
    }
    let c = FlCell { v: 10 };
    let u: i64 = ctx_src;
    let r = c.fl_get();
    r
}

pub fn ctrl_1_mpsc() {
    let _a = p("fixture.rs:205:8 ctrl_1_mpsc");
    let ctx_s = source();
    let ctx_ch = std::sync::mpsc::channel::<i64>();
    let ctx_tx = ctx_ch.0;
    let ctx_rx = ctx_ch.1;
    let ctx_h = std::thread::spawn(move || {
        let _a = p("fixture.rs:211:36 closure");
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
    let _a = p("fixture.rs:224:8 ctx_scope_c");
    trait FlT {
        type Out;
        const K: i64;
        fn fl_get(&self) -> Self::Out;
    }
    struct FlCell<T> { v: T }
    impl FlT for FlCell<i64> {
        type Out = i64;
        const K: i64 = 3;
        fn fl_get(&self) -> i64 { self.v + Self::K }
    }
    impl FlT for FlCell<String> {
        type Out = String;
        const K: i64 = 3;
        fn fl_get(&self) -> String {
            let _a = p("fixture.rs:240:12 FlCell::fl_get");
            format!("{}{}", self.v, Self::K)
        }
    }
    let c = FlCell { v: 10 };
    let u: i64 = ctx_src;
    let r = c.fl_get();
    r
}

pub fn ctrl_1_scope() {
    let _a = p("fixture.rs:251:8 ctrl_1_scope");
    let ctx_s = source();
    let ctx_r = std::thread::scope(|s| -> i64 {
        let _a = p("fixture.rs:254:37 closure");
        let ctx_h = s.spawn(|| -> i64 {
            let _a = p("fixture.rs:256:29 closure");
            ctx_scope_c(ctx_s)
        });
        let ctx_j = ctx_h.join();
        ctx_j.unwrap()
    });
    sink(ctx_r);
}
