use crate::rt::{p, t};

pub fn fixture() {
    let _a = p("fixture.rs:3:8 fixture");
    t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{sink, source};

pub fn ctx_thread_e(ctx_src: i64) {
    let _a = p("fixture.rs:12:8 ctx_thread_e");
    struct OvW(i64);
    
    impl std::ops::Div for OvW {
        type Output = OvW;
        fn div(self, o: OvW) -> OvW {
            let _a = p("fixture.rs:18:12 div");
            OvW(self.0 / o.0)
        }
    }
    let a: i64 = ctx_src;
    let b: i64 = (20 & 7) + 1;
    let _k = 30;
    let r = a / b;
    let d: i64 = 40;
    let e: i64 = (50 & 7) + 1;
    let x = OvW(d);
    let y = OvW(e);
    let q = x / y;
    sink(r ^ q.0);
}

pub fn flow_left_thread() {
    let _a = p("fixture.rs:35:8 flow_left_thread");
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
    struct OvW(i64);
    
    impl std::ops::Div for OvW {
        type Output = OvW;
        fn div(self, o: OvW) -> OvW {
            let _a = p("fixture.rs:52:12 div");
            OvW(self.0 / o.0)
        }
    }
    let a: i64 = ctx_src;
    let b: i64 = (20 & 7) + 1;
    let _k = 30;
    let r = a / b;
    let d: i64 = 40;
    let e: i64 = (50 & 7) + 1;
    let x = OvW(d);
    let y = OvW(e);
    let q = x / y;
    sink(r ^ q.0);
}

pub fn flow_left_mpsc() {
    let _a = p("fixture.rs:69:8 flow_left_mpsc");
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
    struct OvW(i64);
    
    impl std::ops::Div for OvW {
        type Output = OvW;
        fn div(self, o: OvW) -> OvW {
            let _a = p("fixture.rs:93:12 div");
            OvW(self.0 / o.0)
        }
    }
    let a: i64 = ctx_src;
    let b: i64 = (20 & 7) + 1;
    let _k = 30;
    let r = a / b;
    let d: i64 = 40;
    let e: i64 = (50 & 7) + 1;
    let x = OvW(d);
    let y = OvW(e);
    let q = x / y;
    sink(r ^ q.0);
}

pub fn flow_left_scope() {
    let _a = p("fixture.rs:110:8 flow_left_scope");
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

pub fn ctx_thread_c(ctx_src: i64) {
    let _a = p("fixture.rs:124:8 ctx_thread_c");
    struct OvW(i64);
    
    impl std::ops::Div for OvW {
        type Output = OvW;
        fn div(self, o: OvW) -> OvW {
            let _a = p("fixture.rs:130:12 div");
            OvW(self.0 / o.0)
        }
    }
    let a: i64 = 10;
    let b: i64 = (20 & 7) + 1;
    let _k = ctx_src;
    let r = a / b;
    let d: i64 = 40;
    let e: i64 = (50 & 7) + 1;
    let x = OvW(d);
    let y = OvW(e);
    let q = x / y;
    sink(r ^ q.0);
}

pub fn ctrl_1_thread() {
    let _a = p("fixture.rs:147:8 ctrl_1_thread");
    let ctx_s = source();
    let ctx_h = std::thread::spawn(move || {
        let _a = p("fixture.rs:150:36 closure");
        ctx_thread_c(ctx_s);
    });
    let ctx_r = ctx_h.join();
    ctx_r.unwrap();
}

pub fn ctx_mpsc_c(ctx_src: i64) {
    let _a = p("fixture.rs:158:8 ctx_mpsc_c");
    struct OvW(i64);
    
    impl std::ops::Div for OvW {
        type Output = OvW;
        fn div(self, o: OvW) -> OvW {
            let _a = p("fixture.rs:164:12 div");
            OvW(self.0 / o.0)
        }
    }
    let a: i64 = 10;
    let b: i64 = (20 & 7) + 1;
    let _k = ctx_src;
    let r = a / b;
    let d: i64 = 40;
    let e: i64 = (50 & 7) + 1;
    let x = OvW(d);
    let y = OvW(e);
    let q = x / y;
    sink(r ^ q.0);
}

pub fn ctrl_1_mpsc() {
    let _a = p("fixture.rs:181:8 ctrl_1_mpsc");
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
    ctx_mpsc_c(ctx_v);
}

pub fn ctx_scope_c(ctx_src: i64) {
    let _a = p("fixture.rs:199:8 ctx_scope_c");
    struct OvW(i64);
    
    impl std::ops::Div for OvW {
        type Output = OvW;
        fn div(self, o: OvW) -> OvW {
            let _a = p("fixture.rs:205:12 div");
            OvW(self.0 / o.0)
        }
    }
    let a: i64 = 10;
    let b: i64 = (20 & 7) + 1;
    let _k = ctx_src;
    let r = a / b;
    let d: i64 = 40;
    let e: i64 = (50 & 7) + 1;
    let x = OvW(d);
    let y = OvW(e);
    let q = x / y;
    sink(r ^ q.0);
}

pub fn ctrl_1_scope() {
    let _a = p("fixture.rs:222:8 ctrl_1_scope");
    let ctx_s = source();
    std::thread::scope(|s| {
        let _a = p("fixture.rs:225:25 closure");
        let ctx_h = s.spawn(|| {
            let _a = p("fixture.rs:227:29 closure");
            ctx_scope_c(ctx_s);
        });
        let ctx_r = ctx_h.join();
        ctx_r.unwrap();
    });
}
