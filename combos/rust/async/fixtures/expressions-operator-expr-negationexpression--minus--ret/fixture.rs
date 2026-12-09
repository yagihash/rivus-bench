use crate::rt::{p, t};

pub fn fixture() {
    let _a = p("fixture.rs:3:8 fixture");
    t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{sink, source};

pub fn ctx_thread_e(ctx_src: i64) -> i64 {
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
    r ^ q.0
}

pub fn flow_operand_thread() {
    let _a = p("fixture.rs:32:8 flow_operand_thread");
    let ctx_s = source();
    let ctx_h = std::thread::spawn(move || -> i64 {
        let _a = p("fixture.rs:35:36 closure");
        ctx_thread_e(ctx_s)
    });
    let ctx_j = ctx_h.join();
    let ctx_r = ctx_j.unwrap();
    sink(ctx_r);
}

pub fn ctx_mpsc_e(ctx_src: i64) -> i64 {
    let _a = p("fixture.rs:44:8 ctx_mpsc_e");
    struct OvN(i64);
    
    impl std::ops::Neg for OvN {
        type Output = OvN;
        fn neg(self) -> OvN {
            let _a = p("fixture.rs:50:12 neg");
            OvN(-self.0)
        }
    }
    let a: i64 = ctx_src;
    let _k = 20;
    let r = -a;
    let c: i64 = 30;
    let w = OvN(c);
    let q = -w;
    r ^ q.0
}

pub fn flow_operand_mpsc() {
    let _a = p("fixture.rs:64:8 flow_operand_mpsc");
    let ctx_s = source();
    let ctx_ch = std::sync::mpsc::channel::<i64>();
    let ctx_tx = ctx_ch.0;
    let ctx_rx = ctx_ch.1;
    let ctx_h = std::thread::spawn(move || {
        let _a = p("fixture.rs:70:36 closure");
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
    let _a = p("fixture.rs:83:8 ctx_scope_e");
    struct OvN(i64);
    
    impl std::ops::Neg for OvN {
        type Output = OvN;
        fn neg(self) -> OvN {
            let _a = p("fixture.rs:89:12 neg");
            OvN(-self.0)
        }
    }
    let a: i64 = ctx_src;
    let _k = 20;
    let r = -a;
    let c: i64 = 30;
    let w = OvN(c);
    let q = -w;
    r ^ q.0
}

pub fn flow_operand_scope() {
    let _a = p("fixture.rs:103:8 flow_operand_scope");
    let ctx_s = source();
    let ctx_r = std::thread::scope(|s| -> i64 {
        let _a = p("fixture.rs:106:37 closure");
        let ctx_h = s.spawn(|| -> i64 {
            let _a = p("fixture.rs:108:29 closure");
            ctx_scope_e(ctx_s)
        });
        let ctx_j = ctx_h.join();
        ctx_j.unwrap()
    });
    sink(ctx_r);
}

pub fn ctx_thread_c(ctx_src: i64) -> i64 {
    let _a = p("fixture.rs:118:8 ctx_thread_c");
    struct OvN(i64);
    
    impl std::ops::Neg for OvN {
        type Output = OvN;
        fn neg(self) -> OvN {
            let _a = p("fixture.rs:124:12 neg");
            OvN(-self.0)
        }
    }
    let a: i64 = 10;
    let _k = ctx_src;
    let r = -a;
    let c: i64 = 30;
    let w = OvN(c);
    let q = -w;
    r ^ q.0
}

pub fn ctrl_1_thread() {
    let _a = p("fixture.rs:138:8 ctrl_1_thread");
    let ctx_s = source();
    let ctx_h = std::thread::spawn(move || -> i64 {
        let _a = p("fixture.rs:141:36 closure");
        ctx_thread_c(ctx_s)
    });
    let ctx_j = ctx_h.join();
    let ctx_r = ctx_j.unwrap();
    sink(ctx_r);
}

pub fn ctx_mpsc_c(ctx_src: i64) -> i64 {
    let _a = p("fixture.rs:150:8 ctx_mpsc_c");
    struct OvN(i64);
    
    impl std::ops::Neg for OvN {
        type Output = OvN;
        fn neg(self) -> OvN {
            let _a = p("fixture.rs:156:12 neg");
            OvN(-self.0)
        }
    }
    let a: i64 = 10;
    let _k = ctx_src;
    let r = -a;
    let c: i64 = 30;
    let w = OvN(c);
    let q = -w;
    r ^ q.0
}

pub fn ctrl_1_mpsc() {
    let _a = p("fixture.rs:170:8 ctrl_1_mpsc");
    let ctx_s = source();
    let ctx_ch = std::sync::mpsc::channel::<i64>();
    let ctx_tx = ctx_ch.0;
    let ctx_rx = ctx_ch.1;
    let ctx_h = std::thread::spawn(move || {
        let _a = p("fixture.rs:176:36 closure");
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
    let _a = p("fixture.rs:189:8 ctx_scope_c");
    struct OvN(i64);
    
    impl std::ops::Neg for OvN {
        type Output = OvN;
        fn neg(self) -> OvN {
            let _a = p("fixture.rs:195:12 neg");
            OvN(-self.0)
        }
    }
    let a: i64 = 10;
    let _k = ctx_src;
    let r = -a;
    let c: i64 = 30;
    let w = OvN(c);
    let q = -w;
    r ^ q.0
}

pub fn ctrl_1_scope() {
    let _a = p("fixture.rs:209:8 ctrl_1_scope");
    let ctx_s = source();
    let ctx_r = std::thread::scope(|s| -> i64 {
        let _a = p("fixture.rs:212:37 closure");
        let ctx_h = s.spawn(|| -> i64 {
            let _a = p("fixture.rs:214:29 closure");
            ctx_scope_c(ctx_s)
        });
        let ctx_j = ctx_h.join();
        ctx_j.unwrap()
    });
    sink(ctx_r);
}
