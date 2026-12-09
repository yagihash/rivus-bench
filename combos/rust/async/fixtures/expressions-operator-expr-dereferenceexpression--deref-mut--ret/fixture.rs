use crate::rt::{p, t};

pub fn fixture() {
    let _a = p("fixture.rs:3:8 fixture");
    t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{d, sink, source};

pub fn ctx_thread_e(ctx_src: i64) -> i64 {
    let _a = p("fixture.rs:12:8 ctx_thread_e");
    struct OvR<T>(T);
    
    impl<T> std::ops::Deref for OvR<T> {
        type Target = T;
        fn deref(&self) -> &T {
            let _a = p("fixture.rs:18:12 deref");
            &self.0
        }
    }
    
    impl<T> std::ops::DerefMut for OvR<T> {
        fn deref_mut(&mut self) -> &mut T {
            let _a = p("fixture.rs:25:12 deref_mut");
            &mut self.0
        }
    }
    let a: i64 = ctx_src;
    let _k = 30;
    let mut w = OvR(a);
    let seen = (*w).clone();
    *w = 20;
    if crate::rt::d() { seen } else { w.0 }
}

pub fn flow_read_thread() {
    let _a = p("fixture.rs:38:8 flow_read_thread");
    let ctx_s = source();
    let ctx_h = std::thread::spawn(move || -> i64 {
        let _a = p("fixture.rs:41:36 closure");
        ctx_thread_e(ctx_s)
    });
    let ctx_j = ctx_h.join();
    let ctx_r = ctx_j.unwrap();
    sink(ctx_r);
}

pub fn ctx_mpsc_e(ctx_src: i64) -> i64 {
    let _a = p("fixture.rs:50:8 ctx_mpsc_e");
    struct OvR<T>(T);
    
    impl<T> std::ops::Deref for OvR<T> {
        type Target = T;
        fn deref(&self) -> &T {
            let _a = p("fixture.rs:56:12 deref");
            &self.0
        }
    }
    
    impl<T> std::ops::DerefMut for OvR<T> {
        fn deref_mut(&mut self) -> &mut T {
            let _a = p("fixture.rs:63:12 deref_mut");
            &mut self.0
        }
    }
    let a: i64 = ctx_src;
    let _k = 30;
    let mut w = OvR(a);
    let seen = (*w).clone();
    *w = 20;
    if crate::rt::d() { seen } else { w.0 }
}

pub fn flow_read_mpsc() {
    let _a = p("fixture.rs:76:8 flow_read_mpsc");
    let ctx_s = source();
    let ctx_ch = std::sync::mpsc::channel::<i64>();
    let ctx_tx = ctx_ch.0;
    let ctx_rx = ctx_ch.1;
    let ctx_h = std::thread::spawn(move || {
        let _a = p("fixture.rs:82:36 closure");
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
    let _a = p("fixture.rs:95:8 ctx_scope_e");
    struct OvR<T>(T);
    
    impl<T> std::ops::Deref for OvR<T> {
        type Target = T;
        fn deref(&self) -> &T {
            let _a = p("fixture.rs:101:12 deref");
            &self.0
        }
    }
    
    impl<T> std::ops::DerefMut for OvR<T> {
        fn deref_mut(&mut self) -> &mut T {
            let _a = p("fixture.rs:108:12 deref_mut");
            &mut self.0
        }
    }
    let a: i64 = ctx_src;
    let _k = 30;
    let mut w = OvR(a);
    let seen = (*w).clone();
    *w = 20;
    if crate::rt::d() { seen } else { w.0 }
}

pub fn flow_read_scope() {
    let _a = p("fixture.rs:121:8 flow_read_scope");
    let ctx_s = source();
    let ctx_r = std::thread::scope(|s| -> i64 {
        let _a = p("fixture.rs:124:37 closure");
        let ctx_h = s.spawn(|| -> i64 {
            let _a = p("fixture.rs:126:29 closure");
            ctx_scope_e(ctx_s)
        });
        let ctx_j = ctx_h.join();
        ctx_j.unwrap()
    });
    sink(ctx_r);
}

pub fn ctx_thread_c(ctx_src: i64) -> i64 {
    let _a = p("fixture.rs:136:8 ctx_thread_c");
    struct OvR<T>(T);
    
    impl<T> std::ops::Deref for OvR<T> {
        type Target = T;
        fn deref(&self) -> &T {
            let _a = p("fixture.rs:142:12 deref");
            &self.0
        }
    }
    
    impl<T> std::ops::DerefMut for OvR<T> {
        fn deref_mut(&mut self) -> &mut T {
            let _a = p("fixture.rs:149:12 deref_mut");
            &mut self.0
        }
    }
    let a: i64 = 10;
    let _k = ctx_src;
    let mut w = OvR(a);
    let seen = (*w).clone();
    *w = 20;
    if crate::rt::d() { seen } else { w.0 }
}

pub fn ctrl_1_thread() {
    let _a = p("fixture.rs:162:8 ctrl_1_thread");
    let ctx_s = source();
    let ctx_h = std::thread::spawn(move || -> i64 {
        let _a = p("fixture.rs:165:36 closure");
        ctx_thread_c(ctx_s)
    });
    let ctx_j = ctx_h.join();
    let ctx_r = ctx_j.unwrap();
    sink(ctx_r);
}

pub fn ctx_mpsc_c(ctx_src: i64) -> i64 {
    let _a = p("fixture.rs:174:8 ctx_mpsc_c");
    struct OvR<T>(T);
    
    impl<T> std::ops::Deref for OvR<T> {
        type Target = T;
        fn deref(&self) -> &T {
            let _a = p("fixture.rs:180:12 deref");
            &self.0
        }
    }
    
    impl<T> std::ops::DerefMut for OvR<T> {
        fn deref_mut(&mut self) -> &mut T {
            let _a = p("fixture.rs:187:12 deref_mut");
            &mut self.0
        }
    }
    let a: i64 = 10;
    let _k = ctx_src;
    let mut w = OvR(a);
    let seen = (*w).clone();
    *w = 20;
    if crate::rt::d() { seen } else { w.0 }
}

pub fn ctrl_1_mpsc() {
    let _a = p("fixture.rs:200:8 ctrl_1_mpsc");
    let ctx_s = source();
    let ctx_ch = std::sync::mpsc::channel::<i64>();
    let ctx_tx = ctx_ch.0;
    let ctx_rx = ctx_ch.1;
    let ctx_h = std::thread::spawn(move || {
        let _a = p("fixture.rs:206:36 closure");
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
    let _a = p("fixture.rs:219:8 ctx_scope_c");
    struct OvR<T>(T);
    
    impl<T> std::ops::Deref for OvR<T> {
        type Target = T;
        fn deref(&self) -> &T {
            let _a = p("fixture.rs:225:12 deref");
            &self.0
        }
    }
    
    impl<T> std::ops::DerefMut for OvR<T> {
        fn deref_mut(&mut self) -> &mut T {
            let _a = p("fixture.rs:232:12 deref_mut");
            &mut self.0
        }
    }
    let a: i64 = 10;
    let _k = ctx_src;
    let mut w = OvR(a);
    let seen = (*w).clone();
    *w = 20;
    if crate::rt::d() { seen } else { w.0 }
}

pub fn ctrl_1_scope() {
    let _a = p("fixture.rs:245:8 ctrl_1_scope");
    let ctx_s = source();
    let ctx_r = std::thread::scope(|s| -> i64 {
        let _a = p("fixture.rs:248:37 closure");
        let ctx_h = s.spawn(|| -> i64 {
            let _a = p("fixture.rs:250:29 closure");
            ctx_scope_c(ctx_s)
        });
        let ctx_j = ctx_h.join();
        ctx_j.unwrap()
    });
    sink(ctx_r);
}
