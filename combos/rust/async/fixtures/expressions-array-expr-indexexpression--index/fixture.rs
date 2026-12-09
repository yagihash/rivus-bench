use crate::rt::{p, t};

pub fn fixture() {
    let _a = p("fixture.rs:3:8 fixture");
    t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{d, sink, sink_string, source, source_string};

pub fn ctx_thread_e(ctx_src: i64) {
    let _a = p("fixture.rs:12:8 ctx_thread_e");
    struct OvX<T>([T; 2]);
    
    impl<T> std::ops::Index<usize> for OvX<T> {
        type Output = T;
        fn index(&self, i: usize) -> &T {
            let _a = p("fixture.rs:18:12 index");
            &self.0[i]
        }
    }
    let _k = 30;
    let p = ctx_src;
    let q = 20;
    let arr = [p, q];
    let x = OvX(arr);
    let f = x[0].clone();
    let s = x[1].clone();
    let r = if crate::rt::d() { f } else { s };
    sink(r);
}

pub fn flow_first_thread() {
    let _a = p("fixture.rs:34:8 flow_first_thread");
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
    struct OvX<T>([T; 2]);
    
    impl<T> std::ops::Index<usize> for OvX<T> {
        type Output = T;
        fn index(&self, i: usize) -> &T {
            let _a = p("fixture.rs:51:12 index");
            &self.0[i]
        }
    }
    let _k = 30;
    let p = ctx_src;
    let q = 20;
    let arr = [p, q];
    let x = OvX(arr);
    let f = x[0].clone();
    let s = x[1].clone();
    let r = if crate::rt::d() { f } else { s };
    sink(r);
}

pub fn flow_first_mpsc() {
    let _a = p("fixture.rs:67:8 flow_first_mpsc");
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
    struct OvX<T>([T; 2]);
    
    impl<T> std::ops::Index<usize> for OvX<T> {
        type Output = T;
        fn index(&self, i: usize) -> &T {
            let _a = p("fixture.rs:91:12 index");
            &self.0[i]
        }
    }
    let _k = 30;
    let p = ctx_src;
    let q = 20;
    let arr = [p, q];
    let x = OvX(arr);
    let f = x[0].clone();
    let s = x[1].clone();
    let r = if crate::rt::d() { f } else { s };
    sink(r);
}

pub fn flow_first_scope() {
    let _a = p("fixture.rs:107:8 flow_first_scope");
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
    struct OvX<T>([T; 2]);
    
    impl<T> std::ops::Index<usize> for OvX<T> {
        type Output = T;
        fn index(&self, i: usize) -> &T {
            let _a = p("fixture.rs:127:12 index");
            &self.0[i]
        }
    }
    let _k = ctx_src;
    let p = 10;
    let q = 20;
    let arr = [p, q];
    let x = OvX(arr);
    let f = x[0].clone();
    let s = x[1].clone();
    let r = if crate::rt::d() { f } else { s };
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
    struct OvX<T>([T; 2]);
    
    impl<T> std::ops::Index<usize> for OvX<T> {
        type Output = T;
        fn index(&self, i: usize) -> &T {
            let _a = p("fixture.rs:160:12 index");
            &self.0[i]
        }
    }
    let _k = ctx_src;
    let p = 10;
    let q = 20;
    let arr = [p, q];
    let x = OvX(arr);
    let f = x[0].clone();
    let s = x[1].clone();
    let r = if crate::rt::d() { f } else { s };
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
    struct OvX<T>([T; 2]);
    
    impl<T> std::ops::Index<usize> for OvX<T> {
        type Output = T;
        fn index(&self, i: usize) -> &T {
            let _a = p("fixture.rs:200:12 index");
            &self.0[i]
        }
    }
    let _k = ctx_src;
    let p = 10;
    let q = 20;
    let arr = [p, q];
    let x = OvX(arr);
    let f = x[0].clone();
    let s = x[1].clone();
    let r = if crate::rt::d() { f } else { s };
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
    struct OvX<T>([T; 2]);
    
    impl<T> std::ops::Index<usize> for OvX<T> {
        type Output = T;
        fn index(&self, i: usize) -> &T {
            let _a = p("fixture.rs:236:12 index");
            &self.0[i]
        }
    }
    let _k = "c30".to_string();
    let p = ctx_src;
    let q = "c20".to_string();
    let arr = [p, q];
    let x = OvX(arr);
    let f = x[0].clone();
    let s = x[1].clone();
    let r = if crate::rt::d() { f } else { s };
    sink_string(r);
}

pub fn flow_first_string_thread() {
    let _a = p("fixture.rs:252:8 flow_first_string_thread");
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
    struct OvX<T>([T; 2]);
    
    impl<T> std::ops::Index<usize> for OvX<T> {
        type Output = T;
        fn index(&self, i: usize) -> &T {
            let _a = p("fixture.rs:269:12 index");
            &self.0[i]
        }
    }
    let _k = "c30".to_string();
    let p = ctx_src;
    let q = "c20".to_string();
    let arr = [p, q];
    let x = OvX(arr);
    let f = x[0].clone();
    let s = x[1].clone();
    let r = if crate::rt::d() { f } else { s };
    sink_string(r);
}

pub fn flow_first_string_mpsc() {
    let _a = p("fixture.rs:285:8 flow_first_string_mpsc");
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
    struct OvX<T>([T; 2]);
    
    impl<T> std::ops::Index<usize> for OvX<T> {
        type Output = T;
        fn index(&self, i: usize) -> &T {
            let _a = p("fixture.rs:309:12 index");
            &self.0[i]
        }
    }
    let _k = "c30".to_string();
    let p = ctx_src;
    let q = "c20".to_string();
    let arr = [p, q];
    let x = OvX(arr);
    let f = x[0].clone();
    let s = x[1].clone();
    let r = if crate::rt::d() { f } else { s };
    sink_string(r);
}

pub fn flow_first_string_scope() {
    let _a = p("fixture.rs:325:8 flow_first_string_scope");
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
    struct OvX<T>([T; 2]);
    
    impl<T> std::ops::Index<usize> for OvX<T> {
        type Output = T;
        fn index(&self, i: usize) -> &T {
            let _a = p("fixture.rs:345:12 index");
            &self.0[i]
        }
    }
    let _k = ctx_src;
    let p = "c10".to_string();
    let q = "c20".to_string();
    let arr = [p, q];
    let x = OvX(arr);
    let f = x[0].clone();
    let s = x[1].clone();
    let r = if crate::rt::d() { f } else { s };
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
    struct OvX<T>([T; 2]);
    
    impl<T> std::ops::Index<usize> for OvX<T> {
        type Output = T;
        fn index(&self, i: usize) -> &T {
            let _a = p("fixture.rs:378:12 index");
            &self.0[i]
        }
    }
    let _k = ctx_src;
    let p = "c10".to_string();
    let q = "c20".to_string();
    let arr = [p, q];
    let x = OvX(arr);
    let f = x[0].clone();
    let s = x[1].clone();
    let r = if crate::rt::d() { f } else { s };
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
    struct OvX<T>([T; 2]);
    
    impl<T> std::ops::Index<usize> for OvX<T> {
        type Output = T;
        fn index(&self, i: usize) -> &T {
            let _a = p("fixture.rs:418:12 index");
            &self.0[i]
        }
    }
    let _k = ctx_src;
    let p = "c10".to_string();
    let q = "c20".to_string();
    let arr = [p, q];
    let x = OvX(arr);
    let f = x[0].clone();
    let s = x[1].clone();
    let r = if crate::rt::d() { f } else { s };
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
