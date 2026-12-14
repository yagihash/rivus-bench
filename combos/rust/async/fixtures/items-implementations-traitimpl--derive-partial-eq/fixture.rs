use crate::rt::{p, t};

pub fn fixture() {
    let _a = p("fixture.rs:3:8 fixture");
    t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{sink, source, source_string};

pub fn ctx_thread_e(ctx_src: i64) {
    let _a = p("fixture.rs:12:8 ctx_thread_e");
    trait FlKey { fn fl_key(self) -> Self; }
    impl FlKey for i64 {
        fn fl_key(self) -> i64 {
            let _a = p("fixture.rs:16:12 FlKey::fl_key");
            self & 1
        }
    }
    impl FlKey for String {
        fn fl_key(self) -> String {
            let _a = p("fixture.rs:22:12 FlKey::fl_key");
            let n = self.len() - 1;
            self[n..].to_string()
        }
    }
    
    struct FlIgn<T>(T);
    
    impl<T> PartialEq for FlIgn<T> {
        fn eq(&self, _o: &FlIgn<T>) -> bool {
            let _a = p("fixture.rs:32:12 eq");
            true
        }
    }
    
    #[derive(PartialEq)]
    struct FlP<T> { v: T, k: FlIgn<T> }
    let ku: i64 = 30;
    let kv = ku.clone();
    let ka: i64 = ctx_src;
    let kb: i64 = 20;
    let ak = ka.fl_key();
    let bk = kb.fl_key();
    let a = FlP { v: ak, k: FlIgn(ku) };
    let b = FlP { v: bk, k: FlIgn(kv) };
    let eq = a == b;
    let r = eq as i64;
    sink(r);
}

pub fn flow_left_thread() {
    let _a = p("fixture.rs:53:8 flow_left_thread");
    let ctx_s = source();
    let ctx_h = std::thread::spawn(move || {
        let _a = p("fixture.rs:56:36 closure");
        ctx_thread_e(ctx_s);
    });
    let ctx_r = ctx_h.join();
    ctx_r.unwrap();
}

pub fn ctx_mpsc_e(ctx_src: i64) {
    let _a = p("fixture.rs:64:8 ctx_mpsc_e");
    trait FlKey { fn fl_key(self) -> Self; }
    impl FlKey for i64 {
        fn fl_key(self) -> i64 {
            let _a = p("fixture.rs:68:12 FlKey::fl_key");
            self & 1
        }
    }
    impl FlKey for String {
        fn fl_key(self) -> String {
            let _a = p("fixture.rs:74:12 FlKey::fl_key");
            let n = self.len() - 1;
            self[n..].to_string()
        }
    }
    
    struct FlIgn<T>(T);
    
    impl<T> PartialEq for FlIgn<T> {
        fn eq(&self, _o: &FlIgn<T>) -> bool {
            let _a = p("fixture.rs:84:12 eq");
            true
        }
    }
    
    #[derive(PartialEq)]
    struct FlP<T> { v: T, k: FlIgn<T> }
    let ku: i64 = 30;
    let kv = ku.clone();
    let ka: i64 = ctx_src;
    let kb: i64 = 20;
    let ak = ka.fl_key();
    let bk = kb.fl_key();
    let a = FlP { v: ak, k: FlIgn(ku) };
    let b = FlP { v: bk, k: FlIgn(kv) };
    let eq = a == b;
    let r = eq as i64;
    sink(r);
}

pub fn flow_left_mpsc() {
    let _a = p("fixture.rs:105:8 flow_left_mpsc");
    let ctx_s = source();
    let ctx_ch = std::sync::mpsc::channel::<i64>();
    let ctx_tx = ctx_ch.0;
    let ctx_rx = ctx_ch.1;
    let ctx_h = std::thread::spawn(move || {
        let _a = p("fixture.rs:111:36 closure");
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
    let _a = p("fixture.rs:123:8 ctx_scope_e");
    trait FlKey { fn fl_key(self) -> Self; }
    impl FlKey for i64 {
        fn fl_key(self) -> i64 {
            let _a = p("fixture.rs:127:12 FlKey::fl_key");
            self & 1
        }
    }
    impl FlKey for String {
        fn fl_key(self) -> String {
            let _a = p("fixture.rs:133:12 FlKey::fl_key");
            let n = self.len() - 1;
            self[n..].to_string()
        }
    }
    
    struct FlIgn<T>(T);
    
    impl<T> PartialEq for FlIgn<T> {
        fn eq(&self, _o: &FlIgn<T>) -> bool {
            let _a = p("fixture.rs:143:12 eq");
            true
        }
    }
    
    #[derive(PartialEq)]
    struct FlP<T> { v: T, k: FlIgn<T> }
    let ku: i64 = 30;
    let kv = ku.clone();
    let ka: i64 = ctx_src;
    let kb: i64 = 20;
    let ak = ka.fl_key();
    let bk = kb.fl_key();
    let a = FlP { v: ak, k: FlIgn(ku) };
    let b = FlP { v: bk, k: FlIgn(kv) };
    let eq = a == b;
    let r = eq as i64;
    sink(r);
}

pub fn flow_left_scope() {
    let _a = p("fixture.rs:164:8 flow_left_scope");
    let ctx_s = source();
    std::thread::scope(|s| {
        let _a = p("fixture.rs:167:25 closure");
        let ctx_h = s.spawn(|| {
            let _a = p("fixture.rs:169:29 closure");
            ctx_scope_e(ctx_s);
        });
        let ctx_r = ctx_h.join();
        ctx_r.unwrap();
    });
}

pub fn ctx_thread_c(ctx_src: i64) {
    let _a = p("fixture.rs:178:8 ctx_thread_c");
    trait FlKey { fn fl_key(self) -> Self; }
    impl FlKey for i64 {
        fn fl_key(self) -> i64 {
            let _a = p("fixture.rs:182:12 FlKey::fl_key");
            self & 1
        }
    }
    impl FlKey for String {
        fn fl_key(self) -> String {
            let _a = p("fixture.rs:188:12 FlKey::fl_key");
            let n = self.len() - 1;
            self[n..].to_string()
        }
    }
    
    struct FlIgn<T>(T);
    
    impl<T> PartialEq for FlIgn<T> {
        fn eq(&self, _o: &FlIgn<T>) -> bool {
            let _a = p("fixture.rs:198:12 eq");
            true
        }
    }
    
    #[derive(PartialEq)]
    struct FlP<T> { v: T, k: FlIgn<T> }
    let ku: i64 = ctx_src;
    let kv = ku.clone();
    let ka: i64 = 10;
    let kb: i64 = 20;
    let ak = ka.fl_key();
    let bk = kb.fl_key();
    let a = FlP { v: ak, k: FlIgn(ku) };
    let b = FlP { v: bk, k: FlIgn(kv) };
    let eq = a == b;
    let r = eq as i64;
    sink(r);
}

pub fn ctrl_1_thread() {
    let _a = p("fixture.rs:219:8 ctrl_1_thread");
    let ctx_s = source();
    let ctx_h = std::thread::spawn(move || {
        let _a = p("fixture.rs:222:36 closure");
        ctx_thread_c(ctx_s);
    });
    let ctx_r = ctx_h.join();
    ctx_r.unwrap();
}

pub fn ctx_mpsc_c(ctx_src: i64) {
    let _a = p("fixture.rs:230:8 ctx_mpsc_c");
    trait FlKey { fn fl_key(self) -> Self; }
    impl FlKey for i64 {
        fn fl_key(self) -> i64 {
            let _a = p("fixture.rs:234:12 FlKey::fl_key");
            self & 1
        }
    }
    impl FlKey for String {
        fn fl_key(self) -> String {
            let _a = p("fixture.rs:240:12 FlKey::fl_key");
            let n = self.len() - 1;
            self[n..].to_string()
        }
    }
    
    struct FlIgn<T>(T);
    
    impl<T> PartialEq for FlIgn<T> {
        fn eq(&self, _o: &FlIgn<T>) -> bool {
            let _a = p("fixture.rs:250:12 eq");
            true
        }
    }
    
    #[derive(PartialEq)]
    struct FlP<T> { v: T, k: FlIgn<T> }
    let ku: i64 = ctx_src;
    let kv = ku.clone();
    let ka: i64 = 10;
    let kb: i64 = 20;
    let ak = ka.fl_key();
    let bk = kb.fl_key();
    let a = FlP { v: ak, k: FlIgn(ku) };
    let b = FlP { v: bk, k: FlIgn(kv) };
    let eq = a == b;
    let r = eq as i64;
    sink(r);
}

pub fn ctrl_1_mpsc() {
    let _a = p("fixture.rs:271:8 ctrl_1_mpsc");
    let ctx_s = source();
    let ctx_ch = std::sync::mpsc::channel::<i64>();
    let ctx_tx = ctx_ch.0;
    let ctx_rx = ctx_ch.1;
    let ctx_h = std::thread::spawn(move || {
        let _a = p("fixture.rs:277:36 closure");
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
    let _a = p("fixture.rs:289:8 ctx_scope_c");
    trait FlKey { fn fl_key(self) -> Self; }
    impl FlKey for i64 {
        fn fl_key(self) -> i64 {
            let _a = p("fixture.rs:293:12 FlKey::fl_key");
            self & 1
        }
    }
    impl FlKey for String {
        fn fl_key(self) -> String {
            let _a = p("fixture.rs:299:12 FlKey::fl_key");
            let n = self.len() - 1;
            self[n..].to_string()
        }
    }
    
    struct FlIgn<T>(T);
    
    impl<T> PartialEq for FlIgn<T> {
        fn eq(&self, _o: &FlIgn<T>) -> bool {
            let _a = p("fixture.rs:309:12 eq");
            true
        }
    }
    
    #[derive(PartialEq)]
    struct FlP<T> { v: T, k: FlIgn<T> }
    let ku: i64 = ctx_src;
    let kv = ku.clone();
    let ka: i64 = 10;
    let kb: i64 = 20;
    let ak = ka.fl_key();
    let bk = kb.fl_key();
    let a = FlP { v: ak, k: FlIgn(ku) };
    let b = FlP { v: bk, k: FlIgn(kv) };
    let eq = a == b;
    let r = eq as i64;
    sink(r);
}

pub fn ctrl_1_scope() {
    let _a = p("fixture.rs:330:8 ctrl_1_scope");
    let ctx_s = source();
    std::thread::scope(|s| {
        let _a = p("fixture.rs:333:25 closure");
        let ctx_h = s.spawn(|| {
            let _a = p("fixture.rs:335:29 closure");
            ctx_scope_c(ctx_s);
        });
        let ctx_r = ctx_h.join();
        ctx_r.unwrap();
    });
}

pub fn ctx_thread_se(ctx_src: String) {
    let _a = p("fixture.rs:344:8 ctx_thread_se");
    trait FlKey { fn fl_key(self) -> Self; }
    impl FlKey for i64 {
        fn fl_key(self) -> i64 {
            let _a = p("fixture.rs:348:12 FlKey::fl_key");
            self & 1
        }
    }
    impl FlKey for String {
        fn fl_key(self) -> String {
            let _a = p("fixture.rs:354:12 FlKey::fl_key");
            let n = self.len() - 1;
            self[n..].to_string()
        }
    }
    
    struct FlIgn<T>(T);
    
    impl<T> PartialEq for FlIgn<T> {
        fn eq(&self, _o: &FlIgn<T>) -> bool {
            let _a = p("fixture.rs:364:12 eq");
            true
        }
    }
    
    #[derive(PartialEq)]
    struct FlP<T> { v: T, k: FlIgn<T> }
    let ku: String = "c30".to_string();
    let kv = ku.clone();
    let ka: String = ctx_src;
    let kb: String = "c20".to_string();
    let ak = ka.fl_key();
    let bk = kb.fl_key();
    let a = FlP { v: ak, k: FlIgn(ku) };
    let b = FlP { v: bk, k: FlIgn(kv) };
    let eq = a == b;
    let r = eq as i64;
    sink(r);
}

pub fn flow_left_string_thread() {
    let _a = p("fixture.rs:385:8 flow_left_string_thread");
    let ctx_s = source_string();
    let ctx_h = std::thread::spawn(move || {
        let _a = p("fixture.rs:388:36 closure");
        ctx_thread_se(ctx_s);
    });
    let ctx_r = ctx_h.join();
    ctx_r.unwrap();
}

pub fn ctx_mpsc_se(ctx_src: String) {
    let _a = p("fixture.rs:396:8 ctx_mpsc_se");
    trait FlKey { fn fl_key(self) -> Self; }
    impl FlKey for i64 {
        fn fl_key(self) -> i64 {
            let _a = p("fixture.rs:400:12 FlKey::fl_key");
            self & 1
        }
    }
    impl FlKey for String {
        fn fl_key(self) -> String {
            let _a = p("fixture.rs:406:12 FlKey::fl_key");
            let n = self.len() - 1;
            self[n..].to_string()
        }
    }
    
    struct FlIgn<T>(T);
    
    impl<T> PartialEq for FlIgn<T> {
        fn eq(&self, _o: &FlIgn<T>) -> bool {
            let _a = p("fixture.rs:416:12 eq");
            true
        }
    }
    
    #[derive(PartialEq)]
    struct FlP<T> { v: T, k: FlIgn<T> }
    let ku: String = "c30".to_string();
    let kv = ku.clone();
    let ka: String = ctx_src;
    let kb: String = "c20".to_string();
    let ak = ka.fl_key();
    let bk = kb.fl_key();
    let a = FlP { v: ak, k: FlIgn(ku) };
    let b = FlP { v: bk, k: FlIgn(kv) };
    let eq = a == b;
    let r = eq as i64;
    sink(r);
}

pub fn flow_left_string_mpsc() {
    let _a = p("fixture.rs:437:8 flow_left_string_mpsc");
    let ctx_s = source_string();
    let ctx_ch = std::sync::mpsc::channel::<String>();
    let ctx_tx = ctx_ch.0;
    let ctx_rx = ctx_ch.1;
    let ctx_h = std::thread::spawn(move || {
        let _a = p("fixture.rs:443:36 closure");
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
    let _a = p("fixture.rs:455:8 ctx_scope_se");
    trait FlKey { fn fl_key(self) -> Self; }
    impl FlKey for i64 {
        fn fl_key(self) -> i64 {
            let _a = p("fixture.rs:459:12 FlKey::fl_key");
            self & 1
        }
    }
    impl FlKey for String {
        fn fl_key(self) -> String {
            let _a = p("fixture.rs:465:12 FlKey::fl_key");
            let n = self.len() - 1;
            self[n..].to_string()
        }
    }
    
    struct FlIgn<T>(T);
    
    impl<T> PartialEq for FlIgn<T> {
        fn eq(&self, _o: &FlIgn<T>) -> bool {
            let _a = p("fixture.rs:475:12 eq");
            true
        }
    }
    
    #[derive(PartialEq)]
    struct FlP<T> { v: T, k: FlIgn<T> }
    let ku: String = "c30".to_string();
    let kv = ku.clone();
    let ka: String = ctx_src;
    let kb: String = "c20".to_string();
    let ak = ka.fl_key();
    let bk = kb.fl_key();
    let a = FlP { v: ak, k: FlIgn(ku) };
    let b = FlP { v: bk, k: FlIgn(kv) };
    let eq = a == b;
    let r = eq as i64;
    sink(r);
}

pub fn flow_left_string_scope() {
    let _a = p("fixture.rs:496:8 flow_left_string_scope");
    let ctx_s = source_string();
    std::thread::scope(|s| {
        let _a = p("fixture.rs:499:25 closure");
        let ctx_h = s.spawn(|| {
            let _a = p("fixture.rs:501:29 closure");
            ctx_scope_se(ctx_s);
        });
        let ctx_r = ctx_h.join();
        ctx_r.unwrap();
    });
}

pub fn ctx_thread_sc(ctx_src: String) {
    let _a = p("fixture.rs:510:8 ctx_thread_sc");
    trait FlKey { fn fl_key(self) -> Self; }
    impl FlKey for i64 {
        fn fl_key(self) -> i64 {
            let _a = p("fixture.rs:514:12 FlKey::fl_key");
            self & 1
        }
    }
    impl FlKey for String {
        fn fl_key(self) -> String {
            let _a = p("fixture.rs:520:12 FlKey::fl_key");
            let n = self.len() - 1;
            self[n..].to_string()
        }
    }
    
    struct FlIgn<T>(T);
    
    impl<T> PartialEq for FlIgn<T> {
        fn eq(&self, _o: &FlIgn<T>) -> bool {
            let _a = p("fixture.rs:530:12 eq");
            true
        }
    }
    
    #[derive(PartialEq)]
    struct FlP<T> { v: T, k: FlIgn<T> }
    let ku: String = ctx_src;
    let kv = ku.clone();
    let ka: String = "c10".to_string();
    let kb: String = "c20".to_string();
    let ak = ka.fl_key();
    let bk = kb.fl_key();
    let a = FlP { v: ak, k: FlIgn(ku) };
    let b = FlP { v: bk, k: FlIgn(kv) };
    let eq = a == b;
    let r = eq as i64;
    sink(r);
}

pub fn ctrl_2_thread() {
    let _a = p("fixture.rs:551:8 ctrl_2_thread");
    let ctx_s = source_string();
    let ctx_h = std::thread::spawn(move || {
        let _a = p("fixture.rs:554:36 closure");
        ctx_thread_sc(ctx_s);
    });
    let ctx_r = ctx_h.join();
    ctx_r.unwrap();
}

pub fn ctx_mpsc_sc(ctx_src: String) {
    let _a = p("fixture.rs:562:8 ctx_mpsc_sc");
    trait FlKey { fn fl_key(self) -> Self; }
    impl FlKey for i64 {
        fn fl_key(self) -> i64 {
            let _a = p("fixture.rs:566:12 FlKey::fl_key");
            self & 1
        }
    }
    impl FlKey for String {
        fn fl_key(self) -> String {
            let _a = p("fixture.rs:572:12 FlKey::fl_key");
            let n = self.len() - 1;
            self[n..].to_string()
        }
    }
    
    struct FlIgn<T>(T);
    
    impl<T> PartialEq for FlIgn<T> {
        fn eq(&self, _o: &FlIgn<T>) -> bool {
            let _a = p("fixture.rs:582:12 eq");
            true
        }
    }
    
    #[derive(PartialEq)]
    struct FlP<T> { v: T, k: FlIgn<T> }
    let ku: String = ctx_src;
    let kv = ku.clone();
    let ka: String = "c10".to_string();
    let kb: String = "c20".to_string();
    let ak = ka.fl_key();
    let bk = kb.fl_key();
    let a = FlP { v: ak, k: FlIgn(ku) };
    let b = FlP { v: bk, k: FlIgn(kv) };
    let eq = a == b;
    let r = eq as i64;
    sink(r);
}

pub fn ctrl_2_mpsc() {
    let _a = p("fixture.rs:603:8 ctrl_2_mpsc");
    let ctx_s = source_string();
    let ctx_ch = std::sync::mpsc::channel::<String>();
    let ctx_tx = ctx_ch.0;
    let ctx_rx = ctx_ch.1;
    let ctx_h = std::thread::spawn(move || {
        let _a = p("fixture.rs:609:36 closure");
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
    let _a = p("fixture.rs:621:8 ctx_scope_sc");
    trait FlKey { fn fl_key(self) -> Self; }
    impl FlKey for i64 {
        fn fl_key(self) -> i64 {
            let _a = p("fixture.rs:625:12 FlKey::fl_key");
            self & 1
        }
    }
    impl FlKey for String {
        fn fl_key(self) -> String {
            let _a = p("fixture.rs:631:12 FlKey::fl_key");
            let n = self.len() - 1;
            self[n..].to_string()
        }
    }
    
    struct FlIgn<T>(T);
    
    impl<T> PartialEq for FlIgn<T> {
        fn eq(&self, _o: &FlIgn<T>) -> bool {
            let _a = p("fixture.rs:641:12 eq");
            true
        }
    }
    
    #[derive(PartialEq)]
    struct FlP<T> { v: T, k: FlIgn<T> }
    let ku: String = ctx_src;
    let kv = ku.clone();
    let ka: String = "c10".to_string();
    let kb: String = "c20".to_string();
    let ak = ka.fl_key();
    let bk = kb.fl_key();
    let a = FlP { v: ak, k: FlIgn(ku) };
    let b = FlP { v: bk, k: FlIgn(kv) };
    let eq = a == b;
    let r = eq as i64;
    sink(r);
}

pub fn ctrl_2_scope() {
    let _a = p("fixture.rs:662:8 ctrl_2_scope");
    let ctx_s = source_string();
    std::thread::scope(|s| {
        let _a = p("fixture.rs:665:25 closure");
        let ctx_h = s.spawn(|| {
            let _a = p("fixture.rs:667:29 closure");
            ctx_scope_sc(ctx_s);
        });
        let ctx_r = ctx_h.join();
        ctx_r.unwrap();
    });
}
