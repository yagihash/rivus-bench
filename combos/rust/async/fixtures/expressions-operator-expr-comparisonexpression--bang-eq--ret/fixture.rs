use crate::rt::{p, t};

pub fn fixture() {
    let _a = p("fixture.rs:3:8 fixture");
    t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{sink, source};

pub fn ctx_thread_e(ctx_src: i64) -> i64 {
    let _a = p("fixture.rs:12:8 ctx_thread_e");
    trait OvK: Sized {
        fn key(self) -> Self;
    }
    
    impl OvK for i64 {
        fn key(self) -> i64 {
            let _a = p("fixture.rs:19:12 key");
            self & 3
        }
    }
    
    impl OvK for String {
        fn key(self) -> String {
            let _a = p("fixture.rs:26:12 key");
            let n = self.len() - 1;
            self[n..].to_string()
        }
    }
    
    struct OvC<T>(T);
    
    impl<T: PartialEq> PartialEq for OvC<T> {
        fn eq(&self, o: &OvC<T>) -> bool {
            let _a = p("fixture.rs:36:12 eq");
            self.0 == o.0
        }
    }
    
    impl<T: PartialOrd> PartialOrd for OvC<T> {
        fn partial_cmp(&self, o: &OvC<T>) -> Option<std::cmp::Ordering> {
            let _a = p("fixture.rs:43:12 partial_cmp");
            self.0.partial_cmp(&o.0)
        }
    }
    let a0: i64 = ctx_src;
    let b0: i64 = 30;
    let a = a0.key();
    let b = b0.key();
    let _k = 20;
    let r = (a != b) as i64;
    let e0: i64 = 50;
    let g0: i64 = 70;
    let e1 = e0.key();
    let g1 = g0.key();
    let x = OvC(e1);
    let y = OvC(g1);
    let s = (x != y) as i64;
    r * 2 + s
}

pub fn flow_left_thread() {
    let _a = p("fixture.rs:64:8 flow_left_thread");
    let ctx_s = source();
    let ctx_h = std::thread::spawn(move || -> i64 {
        let _a = p("fixture.rs:67:36 closure");
        ctx_thread_e(ctx_s)
    });
    let ctx_j = ctx_h.join();
    let ctx_r = ctx_j.unwrap();
    sink(ctx_r);
}

pub fn ctx_mpsc_e(ctx_src: i64) -> i64 {
    let _a = p("fixture.rs:76:8 ctx_mpsc_e");
    trait OvK: Sized {
        fn key(self) -> Self;
    }
    
    impl OvK for i64 {
        fn key(self) -> i64 {
            let _a = p("fixture.rs:83:12 key");
            self & 3
        }
    }
    
    impl OvK for String {
        fn key(self) -> String {
            let _a = p("fixture.rs:90:12 key");
            let n = self.len() - 1;
            self[n..].to_string()
        }
    }
    
    struct OvC<T>(T);
    
    impl<T: PartialEq> PartialEq for OvC<T> {
        fn eq(&self, o: &OvC<T>) -> bool {
            let _a = p("fixture.rs:100:12 eq");
            self.0 == o.0
        }
    }
    
    impl<T: PartialOrd> PartialOrd for OvC<T> {
        fn partial_cmp(&self, o: &OvC<T>) -> Option<std::cmp::Ordering> {
            let _a = p("fixture.rs:107:12 partial_cmp");
            self.0.partial_cmp(&o.0)
        }
    }
    let a0: i64 = ctx_src;
    let b0: i64 = 30;
    let a = a0.key();
    let b = b0.key();
    let _k = 20;
    let r = (a != b) as i64;
    let e0: i64 = 50;
    let g0: i64 = 70;
    let e1 = e0.key();
    let g1 = g0.key();
    let x = OvC(e1);
    let y = OvC(g1);
    let s = (x != y) as i64;
    r * 2 + s
}

pub fn flow_left_mpsc() {
    let _a = p("fixture.rs:128:8 flow_left_mpsc");
    let ctx_s = source();
    let ctx_ch = std::sync::mpsc::channel::<i64>();
    let ctx_tx = ctx_ch.0;
    let ctx_rx = ctx_ch.1;
    let ctx_h = std::thread::spawn(move || {
        let _a = p("fixture.rs:134:36 closure");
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
    let _a = p("fixture.rs:147:8 ctx_scope_e");
    trait OvK: Sized {
        fn key(self) -> Self;
    }
    
    impl OvK for i64 {
        fn key(self) -> i64 {
            let _a = p("fixture.rs:154:12 key");
            self & 3
        }
    }
    
    impl OvK for String {
        fn key(self) -> String {
            let _a = p("fixture.rs:161:12 key");
            let n = self.len() - 1;
            self[n..].to_string()
        }
    }
    
    struct OvC<T>(T);
    
    impl<T: PartialEq> PartialEq for OvC<T> {
        fn eq(&self, o: &OvC<T>) -> bool {
            let _a = p("fixture.rs:171:12 eq");
            self.0 == o.0
        }
    }
    
    impl<T: PartialOrd> PartialOrd for OvC<T> {
        fn partial_cmp(&self, o: &OvC<T>) -> Option<std::cmp::Ordering> {
            let _a = p("fixture.rs:178:12 partial_cmp");
            self.0.partial_cmp(&o.0)
        }
    }
    let a0: i64 = ctx_src;
    let b0: i64 = 30;
    let a = a0.key();
    let b = b0.key();
    let _k = 20;
    let r = (a != b) as i64;
    let e0: i64 = 50;
    let g0: i64 = 70;
    let e1 = e0.key();
    let g1 = g0.key();
    let x = OvC(e1);
    let y = OvC(g1);
    let s = (x != y) as i64;
    r * 2 + s
}

pub fn flow_left_scope() {
    let _a = p("fixture.rs:199:8 flow_left_scope");
    let ctx_s = source();
    let ctx_r = std::thread::scope(|s| -> i64 {
        let _a = p("fixture.rs:202:37 closure");
        let ctx_h = s.spawn(|| -> i64 {
            let _a = p("fixture.rs:204:29 closure");
            ctx_scope_e(ctx_s)
        });
        let ctx_j = ctx_h.join();
        ctx_j.unwrap()
    });
    sink(ctx_r);
}

pub fn ctx_thread_c(ctx_src: i64) -> i64 {
    let _a = p("fixture.rs:214:8 ctx_thread_c");
    trait OvK: Sized {
        fn key(self) -> Self;
    }
    
    impl OvK for i64 {
        fn key(self) -> i64 {
            let _a = p("fixture.rs:221:12 key");
            self & 3
        }
    }
    
    impl OvK for String {
        fn key(self) -> String {
            let _a = p("fixture.rs:228:12 key");
            let n = self.len() - 1;
            self[n..].to_string()
        }
    }
    
    struct OvC<T>(T);
    
    impl<T: PartialEq> PartialEq for OvC<T> {
        fn eq(&self, o: &OvC<T>) -> bool {
            let _a = p("fixture.rs:238:12 eq");
            self.0 == o.0
        }
    }
    
    impl<T: PartialOrd> PartialOrd for OvC<T> {
        fn partial_cmp(&self, o: &OvC<T>) -> Option<std::cmp::Ordering> {
            let _a = p("fixture.rs:245:12 partial_cmp");
            self.0.partial_cmp(&o.0)
        }
    }
    let a0: i64 = 10;
    let b0: i64 = 30;
    let a = a0.key();
    let b = b0.key();
    let _k = ctx_src;
    let r = (a != b) as i64;
    let e0: i64 = 50;
    let g0: i64 = 70;
    let e1 = e0.key();
    let g1 = g0.key();
    let x = OvC(e1);
    let y = OvC(g1);
    let s = (x != y) as i64;
    r * 2 + s
}

pub fn ctrl_1_thread() {
    let _a = p("fixture.rs:266:8 ctrl_1_thread");
    let ctx_s = source();
    let ctx_h = std::thread::spawn(move || -> i64 {
        let _a = p("fixture.rs:269:36 closure");
        ctx_thread_c(ctx_s)
    });
    let ctx_j = ctx_h.join();
    let ctx_r = ctx_j.unwrap();
    sink(ctx_r);
}

pub fn ctx_mpsc_c(ctx_src: i64) -> i64 {
    let _a = p("fixture.rs:278:8 ctx_mpsc_c");
    trait OvK: Sized {
        fn key(self) -> Self;
    }
    
    impl OvK for i64 {
        fn key(self) -> i64 {
            let _a = p("fixture.rs:285:12 key");
            self & 3
        }
    }
    
    impl OvK for String {
        fn key(self) -> String {
            let _a = p("fixture.rs:292:12 key");
            let n = self.len() - 1;
            self[n..].to_string()
        }
    }
    
    struct OvC<T>(T);
    
    impl<T: PartialEq> PartialEq for OvC<T> {
        fn eq(&self, o: &OvC<T>) -> bool {
            let _a = p("fixture.rs:302:12 eq");
            self.0 == o.0
        }
    }
    
    impl<T: PartialOrd> PartialOrd for OvC<T> {
        fn partial_cmp(&self, o: &OvC<T>) -> Option<std::cmp::Ordering> {
            let _a = p("fixture.rs:309:12 partial_cmp");
            self.0.partial_cmp(&o.0)
        }
    }
    let a0: i64 = 10;
    let b0: i64 = 30;
    let a = a0.key();
    let b = b0.key();
    let _k = ctx_src;
    let r = (a != b) as i64;
    let e0: i64 = 50;
    let g0: i64 = 70;
    let e1 = e0.key();
    let g1 = g0.key();
    let x = OvC(e1);
    let y = OvC(g1);
    let s = (x != y) as i64;
    r * 2 + s
}

pub fn ctrl_1_mpsc() {
    let _a = p("fixture.rs:330:8 ctrl_1_mpsc");
    let ctx_s = source();
    let ctx_ch = std::sync::mpsc::channel::<i64>();
    let ctx_tx = ctx_ch.0;
    let ctx_rx = ctx_ch.1;
    let ctx_h = std::thread::spawn(move || {
        let _a = p("fixture.rs:336:36 closure");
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
    let _a = p("fixture.rs:349:8 ctx_scope_c");
    trait OvK: Sized {
        fn key(self) -> Self;
    }
    
    impl OvK for i64 {
        fn key(self) -> i64 {
            let _a = p("fixture.rs:356:12 key");
            self & 3
        }
    }
    
    impl OvK for String {
        fn key(self) -> String {
            let _a = p("fixture.rs:363:12 key");
            let n = self.len() - 1;
            self[n..].to_string()
        }
    }
    
    struct OvC<T>(T);
    
    impl<T: PartialEq> PartialEq for OvC<T> {
        fn eq(&self, o: &OvC<T>) -> bool {
            let _a = p("fixture.rs:373:12 eq");
            self.0 == o.0
        }
    }
    
    impl<T: PartialOrd> PartialOrd for OvC<T> {
        fn partial_cmp(&self, o: &OvC<T>) -> Option<std::cmp::Ordering> {
            let _a = p("fixture.rs:380:12 partial_cmp");
            self.0.partial_cmp(&o.0)
        }
    }
    let a0: i64 = 10;
    let b0: i64 = 30;
    let a = a0.key();
    let b = b0.key();
    let _k = ctx_src;
    let r = (a != b) as i64;
    let e0: i64 = 50;
    let g0: i64 = 70;
    let e1 = e0.key();
    let g1 = g0.key();
    let x = OvC(e1);
    let y = OvC(g1);
    let s = (x != y) as i64;
    r * 2 + s
}

pub fn ctrl_1_scope() {
    let _a = p("fixture.rs:401:8 ctrl_1_scope");
    let ctx_s = source();
    let ctx_r = std::thread::scope(|s| -> i64 {
        let _a = p("fixture.rs:404:37 closure");
        let ctx_h = s.spawn(|| -> i64 {
            let _a = p("fixture.rs:406:29 closure");
            ctx_scope_c(ctx_s)
        });
        let ctx_j = ctx_h.join();
        ctx_j.unwrap()
    });
    sink(ctx_r);
}
