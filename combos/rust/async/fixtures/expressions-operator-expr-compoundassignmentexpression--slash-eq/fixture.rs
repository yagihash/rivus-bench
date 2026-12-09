use crate::rt::{p, t};

pub fn fixture() {
    let _a = p("fixture.rs:3:8 fixture");
    t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{sink, source};

pub fn ctx_thread_e(ctx_src: i64) {
    let _a = p("fixture.rs:12:8 ctx_thread_e");
    struct OvA(i64);
    
    impl std::ops::DivAssign for OvA {
        fn div_assign(&mut self, o: OvA) {
            let _a = p("fixture.rs:17:12 div_assign");
            self.0 /= o.0;
        }
    }
    let mut x: i64 = ctx_src;
    let y: i64 = (20 & 7) + 1;
    let _k = 30;
    x /= y;
    let d: i64 = 40;
    let e: i64 = (50 & 7) + 1;
    let mut w = OvA(d);
    let v = OvA(e);
    w /= v;
    sink(x ^ w.0);
}

pub fn flow_left_thread() {
    let _a = p("fixture.rs:34:8 flow_left_thread");
    let ctx_s = source();
    let ctx_h = std::thread::spawn(move || {
        let _a = p("fixture.rs:37:36 closure");
        ctx_thread_e(ctx_s);
    });
    let ctx_r = ctx_h.join();
    ctx_r.unwrap();
}

pub fn ctx_mpsc_e(ctx_src: i64) {
    let _a = p("fixture.rs:45:8 ctx_mpsc_e");
    struct OvA(i64);
    
    impl std::ops::DivAssign for OvA {
        fn div_assign(&mut self, o: OvA) {
            let _a = p("fixture.rs:50:12 div_assign");
            self.0 /= o.0;
        }
    }
    let mut x: i64 = ctx_src;
    let y: i64 = (20 & 7) + 1;
    let _k = 30;
    x /= y;
    let d: i64 = 40;
    let e: i64 = (50 & 7) + 1;
    let mut w = OvA(d);
    let v = OvA(e);
    w /= v;
    sink(x ^ w.0);
}

pub fn flow_left_mpsc() {
    let _a = p("fixture.rs:67:8 flow_left_mpsc");
    let ctx_s = source();
    let ctx_ch = std::sync::mpsc::channel::<i64>();
    let ctx_tx = ctx_ch.0;
    let ctx_rx = ctx_ch.1;
    let ctx_h = std::thread::spawn(move || {
        let _a = p("fixture.rs:73:36 closure");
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
    let _a = p("fixture.rs:85:8 ctx_scope_e");
    struct OvA(i64);
    
    impl std::ops::DivAssign for OvA {
        fn div_assign(&mut self, o: OvA) {
            let _a = p("fixture.rs:90:12 div_assign");
            self.0 /= o.0;
        }
    }
    let mut x: i64 = ctx_src;
    let y: i64 = (20 & 7) + 1;
    let _k = 30;
    x /= y;
    let d: i64 = 40;
    let e: i64 = (50 & 7) + 1;
    let mut w = OvA(d);
    let v = OvA(e);
    w /= v;
    sink(x ^ w.0);
}

pub fn flow_left_scope() {
    let _a = p("fixture.rs:107:8 flow_left_scope");
    let ctx_s = source();
    std::thread::scope(|s| {
        let _a = p("fixture.rs:110:25 closure");
        let ctx_h = s.spawn(|| {
            let _a = p("fixture.rs:112:29 closure");
            ctx_scope_e(ctx_s);
        });
        let ctx_r = ctx_h.join();
        ctx_r.unwrap();
    });
}

pub fn ctx_thread_c(ctx_src: i64) {
    let _a = p("fixture.rs:121:8 ctx_thread_c");
    struct OvA(i64);
    
    impl std::ops::DivAssign for OvA {
        fn div_assign(&mut self, o: OvA) {
            let _a = p("fixture.rs:126:12 div_assign");
            self.0 /= o.0;
        }
    }
    let mut x: i64 = 10;
    let y: i64 = (20 & 7) + 1;
    let _k = ctx_src;
    x /= y;
    let d: i64 = 40;
    let e: i64 = (50 & 7) + 1;
    let mut w = OvA(d);
    let v = OvA(e);
    w /= v;
    sink(x ^ w.0);
}

pub fn ctrl_1_thread() {
    let _a = p("fixture.rs:143:8 ctrl_1_thread");
    let ctx_s = source();
    let ctx_h = std::thread::spawn(move || {
        let _a = p("fixture.rs:146:36 closure");
        ctx_thread_c(ctx_s);
    });
    let ctx_r = ctx_h.join();
    ctx_r.unwrap();
}

pub fn ctx_mpsc_c(ctx_src: i64) {
    let _a = p("fixture.rs:154:8 ctx_mpsc_c");
    struct OvA(i64);
    
    impl std::ops::DivAssign for OvA {
        fn div_assign(&mut self, o: OvA) {
            let _a = p("fixture.rs:159:12 div_assign");
            self.0 /= o.0;
        }
    }
    let mut x: i64 = 10;
    let y: i64 = (20 & 7) + 1;
    let _k = ctx_src;
    x /= y;
    let d: i64 = 40;
    let e: i64 = (50 & 7) + 1;
    let mut w = OvA(d);
    let v = OvA(e);
    w /= v;
    sink(x ^ w.0);
}

pub fn ctrl_1_mpsc() {
    let _a = p("fixture.rs:176:8 ctrl_1_mpsc");
    let ctx_s = source();
    let ctx_ch = std::sync::mpsc::channel::<i64>();
    let ctx_tx = ctx_ch.0;
    let ctx_rx = ctx_ch.1;
    let ctx_h = std::thread::spawn(move || {
        let _a = p("fixture.rs:182:36 closure");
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
    let _a = p("fixture.rs:194:8 ctx_scope_c");
    struct OvA(i64);
    
    impl std::ops::DivAssign for OvA {
        fn div_assign(&mut self, o: OvA) {
            let _a = p("fixture.rs:199:12 div_assign");
            self.0 /= o.0;
        }
    }
    let mut x: i64 = 10;
    let y: i64 = (20 & 7) + 1;
    let _k = ctx_src;
    x /= y;
    let d: i64 = 40;
    let e: i64 = (50 & 7) + 1;
    let mut w = OvA(d);
    let v = OvA(e);
    w /= v;
    sink(x ^ w.0);
}

pub fn ctrl_1_scope() {
    let _a = p("fixture.rs:216:8 ctrl_1_scope");
    let ctx_s = source();
    std::thread::scope(|s| {
        let _a = p("fixture.rs:219:25 closure");
        let ctx_h = s.spawn(|| {
            let _a = p("fixture.rs:221:29 closure");
            ctx_scope_c(ctx_s);
        });
        let ctx_r = ctx_h.join();
        ctx_r.unwrap();
    });
}
