use crate::rt::{p, t};

pub fn fixture() {
    let _a = p("fixture.rs:3:8 fixture");
    t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{sink, source};

pub fn ctx_thread_e(ctx_src: i64) {
    let _a = p("fixture.rs:12:8 ctx_thread_e");
    struct OvN(i64);
    
    impl std::ops::Neg for OvN {
        type Output = OvN;
        fn neg(self) -> OvN {
            let _a = p("fixture.rs:18:12 neg");
            OvN(-self.0)
        }
    }
    let a: i64 = ctx_src;
    let _k = 20;
    let r = -a;
    let c: i64 = 30;
    let w = OvN(c);
    let q = -w;
    sink(r ^ q.0);
}

pub fn flow_operand_thread() {
    let _a = p("fixture.rs:32:8 flow_operand_thread");
    let ctx_s = source();
    let ctx_h = std::thread::spawn(move || {
        let _a = p("fixture.rs:35:36 closure");
        ctx_thread_e(ctx_s);
    });
    let ctx_r = ctx_h.join();
    ctx_r.unwrap();
}

pub fn ctx_mpsc_e(ctx_src: i64) {
    let _a = p("fixture.rs:43:8 ctx_mpsc_e");
    struct OvN(i64);
    
    impl std::ops::Neg for OvN {
        type Output = OvN;
        fn neg(self) -> OvN {
            let _a = p("fixture.rs:49:12 neg");
            OvN(-self.0)
        }
    }
    let a: i64 = ctx_src;
    let _k = 20;
    let r = -a;
    let c: i64 = 30;
    let w = OvN(c);
    let q = -w;
    sink(r ^ q.0);
}

pub fn flow_operand_mpsc() {
    let _a = p("fixture.rs:63:8 flow_operand_mpsc");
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
    ctx_mpsc_e(ctx_v);
}

pub fn ctx_scope_e(ctx_src: i64) {
    let _a = p("fixture.rs:81:8 ctx_scope_e");
    struct OvN(i64);
    
    impl std::ops::Neg for OvN {
        type Output = OvN;
        fn neg(self) -> OvN {
            let _a = p("fixture.rs:87:12 neg");
            OvN(-self.0)
        }
    }
    let a: i64 = ctx_src;
    let _k = 20;
    let r = -a;
    let c: i64 = 30;
    let w = OvN(c);
    let q = -w;
    sink(r ^ q.0);
}

pub fn flow_operand_scope() {
    let _a = p("fixture.rs:101:8 flow_operand_scope");
    let ctx_s = source();
    std::thread::scope(|s| {
        let _a = p("fixture.rs:104:25 closure");
        let ctx_h = s.spawn(|| {
            let _a = p("fixture.rs:106:29 closure");
            ctx_scope_e(ctx_s);
        });
        let ctx_r = ctx_h.join();
        ctx_r.unwrap();
    });
}

pub fn ctx_thread_c(ctx_src: i64) {
    let _a = p("fixture.rs:115:8 ctx_thread_c");
    struct OvN(i64);
    
    impl std::ops::Neg for OvN {
        type Output = OvN;
        fn neg(self) -> OvN {
            let _a = p("fixture.rs:121:12 neg");
            OvN(-self.0)
        }
    }
    let a: i64 = 10;
    let _k = ctx_src;
    let r = -a;
    let c: i64 = 30;
    let w = OvN(c);
    let q = -w;
    sink(r ^ q.0);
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
    struct OvN(i64);
    
    impl std::ops::Neg for OvN {
        type Output = OvN;
        fn neg(self) -> OvN {
            let _a = p("fixture.rs:152:12 neg");
            OvN(-self.0)
        }
    }
    let a: i64 = 10;
    let _k = ctx_src;
    let r = -a;
    let c: i64 = 30;
    let w = OvN(c);
    let q = -w;
    sink(r ^ q.0);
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
    struct OvN(i64);
    
    impl std::ops::Neg for OvN {
        type Output = OvN;
        fn neg(self) -> OvN {
            let _a = p("fixture.rs:190:12 neg");
            OvN(-self.0)
        }
    }
    let a: i64 = 10;
    let _k = ctx_src;
    let r = -a;
    let c: i64 = 30;
    let w = OvN(c);
    let q = -w;
    sink(r ^ q.0);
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
