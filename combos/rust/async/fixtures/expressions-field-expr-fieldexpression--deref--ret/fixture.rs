use crate::rt::{p, t};

pub fn fixture() {
    let _a = p("fixture.rs:3:8 fixture");
    t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{sink, source};

pub fn ctx_thread_e(ctx_src: i64) -> i64 {
    let _a = p("fixture.rs:12:8 ctx_thread_e");
    struct OvS<T> {
        f: T,
        g: T,
    }
    
    struct OvW<T>(OvS<T>);
    
    impl<T> std::ops::Deref for OvW<T> {
        type Target = OvS<T>;
        fn deref(&self) -> &OvS<T> {
            let _a = p("fixture.rs:23:12 deref");
            &self.0
        }
    }
    let a = ctx_src;
    let b = 20;
    let s = OvS { f: a, g: b };
    let w = OvW(s);
    let r = w.f.clone();
    r
}

pub fn flow_read_thread() {
    let _a = p("fixture.rs:36:8 flow_read_thread");
    let ctx_s = source();
    let ctx_h = std::thread::spawn(move || -> i64 {
        let _a = p("fixture.rs:39:36 closure");
        ctx_thread_e(ctx_s)
    });
    let ctx_j = ctx_h.join();
    let ctx_r = ctx_j.unwrap();
    sink(ctx_r);
}

pub fn ctx_mpsc_e(ctx_src: i64) -> i64 {
    let _a = p("fixture.rs:48:8 ctx_mpsc_e");
    struct OvS<T> {
        f: T,
        g: T,
    }
    
    struct OvW<T>(OvS<T>);
    
    impl<T> std::ops::Deref for OvW<T> {
        type Target = OvS<T>;
        fn deref(&self) -> &OvS<T> {
            let _a = p("fixture.rs:59:12 deref");
            &self.0
        }
    }
    let a = ctx_src;
    let b = 20;
    let s = OvS { f: a, g: b };
    let w = OvW(s);
    let r = w.f.clone();
    r
}

pub fn flow_read_mpsc() {
    let _a = p("fixture.rs:72:8 flow_read_mpsc");
    let ctx_s = source();
    let ctx_ch = std::sync::mpsc::channel::<i64>();
    let ctx_tx = ctx_ch.0;
    let ctx_rx = ctx_ch.1;
    let ctx_h = std::thread::spawn(move || {
        let _a = p("fixture.rs:78:36 closure");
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
    let _a = p("fixture.rs:91:8 ctx_scope_e");
    struct OvS<T> {
        f: T,
        g: T,
    }
    
    struct OvW<T>(OvS<T>);
    
    impl<T> std::ops::Deref for OvW<T> {
        type Target = OvS<T>;
        fn deref(&self) -> &OvS<T> {
            let _a = p("fixture.rs:102:12 deref");
            &self.0
        }
    }
    let a = ctx_src;
    let b = 20;
    let s = OvS { f: a, g: b };
    let w = OvW(s);
    let r = w.f.clone();
    r
}

pub fn flow_read_scope() {
    let _a = p("fixture.rs:115:8 flow_read_scope");
    let ctx_s = source();
    let ctx_r = std::thread::scope(|s| -> i64 {
        let _a = p("fixture.rs:118:37 closure");
        let ctx_h = s.spawn(|| -> i64 {
            let _a = p("fixture.rs:120:29 closure");
            ctx_scope_e(ctx_s)
        });
        let ctx_j = ctx_h.join();
        ctx_j.unwrap()
    });
    sink(ctx_r);
}

pub fn ctx_thread_c(ctx_src: i64) -> i64 {
    let _a = p("fixture.rs:130:8 ctx_thread_c");
    struct OvS<T> {
        f: T,
        g: T,
    }
    
    struct OvW<T>(OvS<T>);
    
    impl<T> std::ops::Deref for OvW<T> {
        type Target = OvS<T>;
        fn deref(&self) -> &OvS<T> {
            let _a = p("fixture.rs:141:12 deref");
            &self.0
        }
    }
    let a = 10;
    let b = ctx_src;
    let s = OvS { f: a, g: b };
    let w = OvW(s);
    let r = w.f.clone();
    r
}

pub fn ctrl_1_thread() {
    let _a = p("fixture.rs:154:8 ctrl_1_thread");
    let ctx_s = source();
    let ctx_h = std::thread::spawn(move || -> i64 {
        let _a = p("fixture.rs:157:36 closure");
        ctx_thread_c(ctx_s)
    });
    let ctx_j = ctx_h.join();
    let ctx_r = ctx_j.unwrap();
    sink(ctx_r);
}

pub fn ctx_mpsc_c(ctx_src: i64) -> i64 {
    let _a = p("fixture.rs:166:8 ctx_mpsc_c");
    struct OvS<T> {
        f: T,
        g: T,
    }
    
    struct OvW<T>(OvS<T>);
    
    impl<T> std::ops::Deref for OvW<T> {
        type Target = OvS<T>;
        fn deref(&self) -> &OvS<T> {
            let _a = p("fixture.rs:177:12 deref");
            &self.0
        }
    }
    let a = 10;
    let b = ctx_src;
    let s = OvS { f: a, g: b };
    let w = OvW(s);
    let r = w.f.clone();
    r
}

pub fn ctrl_1_mpsc() {
    let _a = p("fixture.rs:190:8 ctrl_1_mpsc");
    let ctx_s = source();
    let ctx_ch = std::sync::mpsc::channel::<i64>();
    let ctx_tx = ctx_ch.0;
    let ctx_rx = ctx_ch.1;
    let ctx_h = std::thread::spawn(move || {
        let _a = p("fixture.rs:196:36 closure");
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
    let _a = p("fixture.rs:209:8 ctx_scope_c");
    struct OvS<T> {
        f: T,
        g: T,
    }
    
    struct OvW<T>(OvS<T>);
    
    impl<T> std::ops::Deref for OvW<T> {
        type Target = OvS<T>;
        fn deref(&self) -> &OvS<T> {
            let _a = p("fixture.rs:220:12 deref");
            &self.0
        }
    }
    let a = 10;
    let b = ctx_src;
    let s = OvS { f: a, g: b };
    let w = OvW(s);
    let r = w.f.clone();
    r
}

pub fn ctrl_1_scope() {
    let _a = p("fixture.rs:233:8 ctrl_1_scope");
    let ctx_s = source();
    let ctx_r = std::thread::scope(|s| -> i64 {
        let _a = p("fixture.rs:236:37 closure");
        let ctx_h = s.spawn(|| -> i64 {
            let _a = p("fixture.rs:238:29 closure");
            ctx_scope_c(ctx_s)
        });
        let ctx_j = ctx_h.join();
        ctx_j.unwrap()
    });
    sink(ctx_r);
}
