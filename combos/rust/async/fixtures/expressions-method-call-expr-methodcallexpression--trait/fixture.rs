use crate::rt::{p, t};

pub fn fixture() {
    let _a = p("fixture.rs:3:8 fixture");
    t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{d, sink, sink_string, source, source_string};

pub fn ctx_thread_e(ctx_src: i64) {
    let _a = p("fixture.rs:12:8 ctx_thread_e");
    trait OvTr<T> {
        fn add(&self, v: T) -> T;
    }
    
    struct OvM<T>(T);
    
    impl<T: Clone> OvTr<T> for OvM<T> {
        fn add(&self, v: T) -> T {
            let _a = p("fixture.rs:21:12 add");
            if crate::rt::d() { self.0.clone() } else { v }
        }
    }
    let _k = 30;
    let a: i64 = ctx_src;
    let b: i64 = 20;
    let m = OvM(a);
    let r = m.add(b);
    sink(r);
}

pub fn flow_receiver_thread() {
    let _a = p("fixture.rs:34:8 flow_receiver_thread");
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
    trait OvTr<T> {
        fn add(&self, v: T) -> T;
    }
    
    struct OvM<T>(T);
    
    impl<T: Clone> OvTr<T> for OvM<T> {
        fn add(&self, v: T) -> T {
            let _a = p("fixture.rs:54:12 add");
            if crate::rt::d() { self.0.clone() } else { v }
        }
    }
    let _k = 30;
    let a: i64 = ctx_src;
    let b: i64 = 20;
    let m = OvM(a);
    let r = m.add(b);
    sink(r);
}

pub fn flow_receiver_mpsc() {
    let _a = p("fixture.rs:67:8 flow_receiver_mpsc");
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
    trait OvTr<T> {
        fn add(&self, v: T) -> T;
    }
    
    struct OvM<T>(T);
    
    impl<T: Clone> OvTr<T> for OvM<T> {
        fn add(&self, v: T) -> T {
            let _a = p("fixture.rs:94:12 add");
            if crate::rt::d() { self.0.clone() } else { v }
        }
    }
    let _k = 30;
    let a: i64 = ctx_src;
    let b: i64 = 20;
    let m = OvM(a);
    let r = m.add(b);
    sink(r);
}

pub fn flow_receiver_scope() {
    let _a = p("fixture.rs:107:8 flow_receiver_scope");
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
    trait OvTr<T> {
        fn add(&self, v: T) -> T;
    }
    
    struct OvM<T>(T);
    
    impl<T: Clone> OvTr<T> for OvM<T> {
        fn add(&self, v: T) -> T {
            let _a = p("fixture.rs:130:12 add");
            if crate::rt::d() { self.0.clone() } else { v }
        }
    }
    let _k = ctx_src;
    let a: i64 = 10;
    let b: i64 = 20;
    let m = OvM(a);
    let r = m.add(b);
    sink(r);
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
    trait OvTr<T> {
        fn add(&self, v: T) -> T;
    }
    
    struct OvM<T>(T);
    
    impl<T: Clone> OvTr<T> for OvM<T> {
        fn add(&self, v: T) -> T {
            let _a = p("fixture.rs:163:12 add");
            if crate::rt::d() { self.0.clone() } else { v }
        }
    }
    let _k = ctx_src;
    let a: i64 = 10;
    let b: i64 = 20;
    let m = OvM(a);
    let r = m.add(b);
    sink(r);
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
    trait OvTr<T> {
        fn add(&self, v: T) -> T;
    }
    
    struct OvM<T>(T);
    
    impl<T: Clone> OvTr<T> for OvM<T> {
        fn add(&self, v: T) -> T {
            let _a = p("fixture.rs:203:12 add");
            if crate::rt::d() { self.0.clone() } else { v }
        }
    }
    let _k = ctx_src;
    let a: i64 = 10;
    let b: i64 = 20;
    let m = OvM(a);
    let r = m.add(b);
    sink(r);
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

pub fn ctx_thread_se(ctx_src: String) {
    let _a = p("fixture.rs:230:8 ctx_thread_se");
    trait OvTr<T> {
        fn add(&self, v: T) -> T;
    }
    
    struct OvM<T>(T);
    
    impl<T: Clone> OvTr<T> for OvM<T> {
        fn add(&self, v: T) -> T {
            let _a = p("fixture.rs:239:12 add");
            if crate::rt::d() { self.0.clone() } else { v }
        }
    }
    let _k = "c30".to_string();
    let a: String = ctx_src;
    let b: String = "c20".to_string();
    let m = OvM(a);
    let r = m.add(b);
    sink_string(r);
}

pub fn flow_receiver_string_thread() {
    let _a = p("fixture.rs:252:8 flow_receiver_string_thread");
    let ctx_s = source_string();
    let ctx_h = std::thread::spawn(move || {
        let _a = p("fixture.rs:255:36 closure");
        ctx_thread_se(ctx_s);
    });
    let ctx_r = ctx_h.join();
    ctx_r.unwrap();
}

pub fn ctx_mpsc_se(ctx_src: String) {
    let _a = p("fixture.rs:263:8 ctx_mpsc_se");
    trait OvTr<T> {
        fn add(&self, v: T) -> T;
    }
    
    struct OvM<T>(T);
    
    impl<T: Clone> OvTr<T> for OvM<T> {
        fn add(&self, v: T) -> T {
            let _a = p("fixture.rs:272:12 add");
            if crate::rt::d() { self.0.clone() } else { v }
        }
    }
    let _k = "c30".to_string();
    let a: String = ctx_src;
    let b: String = "c20".to_string();
    let m = OvM(a);
    let r = m.add(b);
    sink_string(r);
}

pub fn flow_receiver_string_mpsc() {
    let _a = p("fixture.rs:285:8 flow_receiver_string_mpsc");
    let ctx_s = source_string();
    let ctx_ch = std::sync::mpsc::channel::<String>();
    let ctx_tx = ctx_ch.0;
    let ctx_rx = ctx_ch.1;
    let ctx_h = std::thread::spawn(move || {
        let _a = p("fixture.rs:291:36 closure");
        let ctx_sent = ctx_tx.send(ctx_s);
        ctx_sent.unwrap();
    });
    let ctx_got = ctx_rx.recv();
    let ctx_v = ctx_got.unwrap();
    let ctx_r = ctx_h.join();
    ctx_r.unwrap();
    ctx_mpsc_se(ctx_v);
}

pub fn ctx_scope_se(ctx_src: String) {
    let _a = p("fixture.rs:303:8 ctx_scope_se");
    trait OvTr<T> {
        fn add(&self, v: T) -> T;
    }
    
    struct OvM<T>(T);
    
    impl<T: Clone> OvTr<T> for OvM<T> {
        fn add(&self, v: T) -> T {
            let _a = p("fixture.rs:312:12 add");
            if crate::rt::d() { self.0.clone() } else { v }
        }
    }
    let _k = "c30".to_string();
    let a: String = ctx_src;
    let b: String = "c20".to_string();
    let m = OvM(a);
    let r = m.add(b);
    sink_string(r);
}

pub fn flow_receiver_string_scope() {
    let _a = p("fixture.rs:325:8 flow_receiver_string_scope");
    let ctx_s = source_string();
    std::thread::scope(|s| {
        let _a = p("fixture.rs:328:25 closure");
        let ctx_h = s.spawn(|| {
            let _a = p("fixture.rs:330:29 closure");
            ctx_scope_se(ctx_s);
        });
        let ctx_r = ctx_h.join();
        ctx_r.unwrap();
    });
}

pub fn ctx_thread_sc(ctx_src: String) {
    let _a = p("fixture.rs:339:8 ctx_thread_sc");
    trait OvTr<T> {
        fn add(&self, v: T) -> T;
    }
    
    struct OvM<T>(T);
    
    impl<T: Clone> OvTr<T> for OvM<T> {
        fn add(&self, v: T) -> T {
            let _a = p("fixture.rs:348:12 add");
            if crate::rt::d() { self.0.clone() } else { v }
        }
    }
    let _k = ctx_src;
    let a: String = "c10".to_string();
    let b: String = "c20".to_string();
    let m = OvM(a);
    let r = m.add(b);
    sink_string(r);
}

pub fn ctrl_2_thread() {
    let _a = p("fixture.rs:361:8 ctrl_2_thread");
    let ctx_s = source_string();
    let ctx_h = std::thread::spawn(move || {
        let _a = p("fixture.rs:364:36 closure");
        ctx_thread_sc(ctx_s);
    });
    let ctx_r = ctx_h.join();
    ctx_r.unwrap();
}

pub fn ctx_mpsc_sc(ctx_src: String) {
    let _a = p("fixture.rs:372:8 ctx_mpsc_sc");
    trait OvTr<T> {
        fn add(&self, v: T) -> T;
    }
    
    struct OvM<T>(T);
    
    impl<T: Clone> OvTr<T> for OvM<T> {
        fn add(&self, v: T) -> T {
            let _a = p("fixture.rs:381:12 add");
            if crate::rt::d() { self.0.clone() } else { v }
        }
    }
    let _k = ctx_src;
    let a: String = "c10".to_string();
    let b: String = "c20".to_string();
    let m = OvM(a);
    let r = m.add(b);
    sink_string(r);
}

pub fn ctrl_2_mpsc() {
    let _a = p("fixture.rs:394:8 ctrl_2_mpsc");
    let ctx_s = source_string();
    let ctx_ch = std::sync::mpsc::channel::<String>();
    let ctx_tx = ctx_ch.0;
    let ctx_rx = ctx_ch.1;
    let ctx_h = std::thread::spawn(move || {
        let _a = p("fixture.rs:400:36 closure");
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
    let _a = p("fixture.rs:412:8 ctx_scope_sc");
    trait OvTr<T> {
        fn add(&self, v: T) -> T;
    }
    
    struct OvM<T>(T);
    
    impl<T: Clone> OvTr<T> for OvM<T> {
        fn add(&self, v: T) -> T {
            let _a = p("fixture.rs:421:12 add");
            if crate::rt::d() { self.0.clone() } else { v }
        }
    }
    let _k = ctx_src;
    let a: String = "c10".to_string();
    let b: String = "c20".to_string();
    let m = OvM(a);
    let r = m.add(b);
    sink_string(r);
}

pub fn ctrl_2_scope() {
    let _a = p("fixture.rs:434:8 ctrl_2_scope");
    let ctx_s = source_string();
    std::thread::scope(|s| {
        let _a = p("fixture.rs:437:25 closure");
        let ctx_h = s.spawn(|| {
            let _a = p("fixture.rs:439:29 closure");
            ctx_scope_sc(ctx_s);
        });
        let ctx_r = ctx_h.join();
        ctx_r.unwrap();
    });
}
