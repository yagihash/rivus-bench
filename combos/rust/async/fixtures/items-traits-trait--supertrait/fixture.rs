use crate::rt::{p, t};

pub fn fixture() {
    let _a = p("fixture.rs:3:8 fixture");
    t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{sink, sink_string, source, source_string};

pub fn ctx_thread_e(ctx_src: i64) {
    let _a = p("fixture.rs:12:8 ctx_thread_e");
    trait FlBump { fn fl_bump(self) -> Self; }
    impl FlBump for i64 {
        fn fl_bump(self) -> i64 {
            let _a = p("fixture.rs:16:12 FlBump::fl_bump");
            self + 1
        }
    }
    impl FlBump for String {
        fn fl_bump(mut self) -> String {
            let _a = p("fixture.rs:22:12 FlBump::fl_bump");
            self.push('1');
            self
        }
    }
    
    trait FlSup<T> {
        fn fl_a(&self) -> T;
    }
    trait FlSub<T: FlBump>: FlSup<T> {
        fn fl_b(&self) -> T {
            let _a = p("fixture.rs:33:12 FlSub::fl_b");
            let v = self.fl_a();
            v.fl_bump()
        }
    }
    struct FlCell<T> { v: T }
    impl<T: Clone> FlSup<T> for FlCell<T> {
        fn fl_a(&self) -> T {
            let _a = p("fixture.rs:41:12 FlCell::fl_a");
            self.v.clone()
        }
    }
    impl<T: Clone + FlBump> FlSub<T> for FlCell<T> {}
    let c = FlCell { v: ctx_src };
    let u: i64 = 20;
    let r = c.fl_b();
    sink(r);
}

pub fn flow_receiver_thread() {
    let _a = p("fixture.rs:53:8 flow_receiver_thread");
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
    trait FlBump { fn fl_bump(self) -> Self; }
    impl FlBump for i64 {
        fn fl_bump(self) -> i64 {
            let _a = p("fixture.rs:68:12 FlBump::fl_bump");
            self + 1
        }
    }
    impl FlBump for String {
        fn fl_bump(mut self) -> String {
            let _a = p("fixture.rs:74:12 FlBump::fl_bump");
            self.push('1');
            self
        }
    }
    
    trait FlSup<T> {
        fn fl_a(&self) -> T;
    }
    trait FlSub<T: FlBump>: FlSup<T> {
        fn fl_b(&self) -> T {
            let _a = p("fixture.rs:85:12 FlSub::fl_b");
            let v = self.fl_a();
            v.fl_bump()
        }
    }
    struct FlCell<T> { v: T }
    impl<T: Clone> FlSup<T> for FlCell<T> {
        fn fl_a(&self) -> T {
            let _a = p("fixture.rs:93:12 FlCell::fl_a");
            self.v.clone()
        }
    }
    impl<T: Clone + FlBump> FlSub<T> for FlCell<T> {}
    let c = FlCell { v: ctx_src };
    let u: i64 = 20;
    let r = c.fl_b();
    sink(r);
}

pub fn flow_receiver_mpsc() {
    let _a = p("fixture.rs:105:8 flow_receiver_mpsc");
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
    trait FlBump { fn fl_bump(self) -> Self; }
    impl FlBump for i64 {
        fn fl_bump(self) -> i64 {
            let _a = p("fixture.rs:127:12 FlBump::fl_bump");
            self + 1
        }
    }
    impl FlBump for String {
        fn fl_bump(mut self) -> String {
            let _a = p("fixture.rs:133:12 FlBump::fl_bump");
            self.push('1');
            self
        }
    }
    
    trait FlSup<T> {
        fn fl_a(&self) -> T;
    }
    trait FlSub<T: FlBump>: FlSup<T> {
        fn fl_b(&self) -> T {
            let _a = p("fixture.rs:144:12 FlSub::fl_b");
            let v = self.fl_a();
            v.fl_bump()
        }
    }
    struct FlCell<T> { v: T }
    impl<T: Clone> FlSup<T> for FlCell<T> {
        fn fl_a(&self) -> T {
            let _a = p("fixture.rs:152:12 FlCell::fl_a");
            self.v.clone()
        }
    }
    impl<T: Clone + FlBump> FlSub<T> for FlCell<T> {}
    let c = FlCell { v: ctx_src };
    let u: i64 = 20;
    let r = c.fl_b();
    sink(r);
}

pub fn flow_receiver_scope() {
    let _a = p("fixture.rs:164:8 flow_receiver_scope");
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
    trait FlBump { fn fl_bump(self) -> Self; }
    impl FlBump for i64 {
        fn fl_bump(self) -> i64 {
            let _a = p("fixture.rs:182:12 FlBump::fl_bump");
            self + 1
        }
    }
    impl FlBump for String {
        fn fl_bump(mut self) -> String {
            let _a = p("fixture.rs:188:12 FlBump::fl_bump");
            self.push('1');
            self
        }
    }
    
    trait FlSup<T> {
        fn fl_a(&self) -> T;
    }
    trait FlSub<T: FlBump>: FlSup<T> {
        fn fl_b(&self) -> T {
            let _a = p("fixture.rs:199:12 FlSub::fl_b");
            let v = self.fl_a();
            v.fl_bump()
        }
    }
    struct FlCell<T> { v: T }
    impl<T: Clone> FlSup<T> for FlCell<T> {
        fn fl_a(&self) -> T {
            let _a = p("fixture.rs:207:12 FlCell::fl_a");
            self.v.clone()
        }
    }
    impl<T: Clone + FlBump> FlSub<T> for FlCell<T> {}
    let c = FlCell { v: 10 };
    let u: i64 = ctx_src;
    let r = c.fl_b();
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
    trait FlBump { fn fl_bump(self) -> Self; }
    impl FlBump for i64 {
        fn fl_bump(self) -> i64 {
            let _a = p("fixture.rs:234:12 FlBump::fl_bump");
            self + 1
        }
    }
    impl FlBump for String {
        fn fl_bump(mut self) -> String {
            let _a = p("fixture.rs:240:12 FlBump::fl_bump");
            self.push('1');
            self
        }
    }
    
    trait FlSup<T> {
        fn fl_a(&self) -> T;
    }
    trait FlSub<T: FlBump>: FlSup<T> {
        fn fl_b(&self) -> T {
            let _a = p("fixture.rs:251:12 FlSub::fl_b");
            let v = self.fl_a();
            v.fl_bump()
        }
    }
    struct FlCell<T> { v: T }
    impl<T: Clone> FlSup<T> for FlCell<T> {
        fn fl_a(&self) -> T {
            let _a = p("fixture.rs:259:12 FlCell::fl_a");
            self.v.clone()
        }
    }
    impl<T: Clone + FlBump> FlSub<T> for FlCell<T> {}
    let c = FlCell { v: 10 };
    let u: i64 = ctx_src;
    let r = c.fl_b();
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
    trait FlBump { fn fl_bump(self) -> Self; }
    impl FlBump for i64 {
        fn fl_bump(self) -> i64 {
            let _a = p("fixture.rs:293:12 FlBump::fl_bump");
            self + 1
        }
    }
    impl FlBump for String {
        fn fl_bump(mut self) -> String {
            let _a = p("fixture.rs:299:12 FlBump::fl_bump");
            self.push('1');
            self
        }
    }
    
    trait FlSup<T> {
        fn fl_a(&self) -> T;
    }
    trait FlSub<T: FlBump>: FlSup<T> {
        fn fl_b(&self) -> T {
            let _a = p("fixture.rs:310:12 FlSub::fl_b");
            let v = self.fl_a();
            v.fl_bump()
        }
    }
    struct FlCell<T> { v: T }
    impl<T: Clone> FlSup<T> for FlCell<T> {
        fn fl_a(&self) -> T {
            let _a = p("fixture.rs:318:12 FlCell::fl_a");
            self.v.clone()
        }
    }
    impl<T: Clone + FlBump> FlSub<T> for FlCell<T> {}
    let c = FlCell { v: 10 };
    let u: i64 = ctx_src;
    let r = c.fl_b();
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
    trait FlBump { fn fl_bump(self) -> Self; }
    impl FlBump for i64 {
        fn fl_bump(self) -> i64 {
            let _a = p("fixture.rs:348:12 FlBump::fl_bump");
            self + 1
        }
    }
    impl FlBump for String {
        fn fl_bump(mut self) -> String {
            let _a = p("fixture.rs:354:12 FlBump::fl_bump");
            self.push('1');
            self
        }
    }
    
    trait FlSup<T> {
        fn fl_a(&self) -> T;
    }
    trait FlSub<T: FlBump>: FlSup<T> {
        fn fl_b(&self) -> T {
            let _a = p("fixture.rs:365:12 FlSub::fl_b");
            let v = self.fl_a();
            v.fl_bump()
        }
    }
    struct FlCell<T> { v: T }
    impl<T: Clone> FlSup<T> for FlCell<T> {
        fn fl_a(&self) -> T {
            let _a = p("fixture.rs:373:12 FlCell::fl_a");
            self.v.clone()
        }
    }
    impl<T: Clone + FlBump> FlSub<T> for FlCell<T> {}
    let c = FlCell { v: ctx_src };
    let u: String = "c20".to_string();
    let r = c.fl_b();
    sink_string(r);
}

pub fn flow_receiver_string_thread() {
    let _a = p("fixture.rs:385:8 flow_receiver_string_thread");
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
    trait FlBump { fn fl_bump(self) -> Self; }
    impl FlBump for i64 {
        fn fl_bump(self) -> i64 {
            let _a = p("fixture.rs:400:12 FlBump::fl_bump");
            self + 1
        }
    }
    impl FlBump for String {
        fn fl_bump(mut self) -> String {
            let _a = p("fixture.rs:406:12 FlBump::fl_bump");
            self.push('1');
            self
        }
    }
    
    trait FlSup<T> {
        fn fl_a(&self) -> T;
    }
    trait FlSub<T: FlBump>: FlSup<T> {
        fn fl_b(&self) -> T {
            let _a = p("fixture.rs:417:12 FlSub::fl_b");
            let v = self.fl_a();
            v.fl_bump()
        }
    }
    struct FlCell<T> { v: T }
    impl<T: Clone> FlSup<T> for FlCell<T> {
        fn fl_a(&self) -> T {
            let _a = p("fixture.rs:425:12 FlCell::fl_a");
            self.v.clone()
        }
    }
    impl<T: Clone + FlBump> FlSub<T> for FlCell<T> {}
    let c = FlCell { v: ctx_src };
    let u: String = "c20".to_string();
    let r = c.fl_b();
    sink_string(r);
}

pub fn flow_receiver_string_mpsc() {
    let _a = p("fixture.rs:437:8 flow_receiver_string_mpsc");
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
    trait FlBump { fn fl_bump(self) -> Self; }
    impl FlBump for i64 {
        fn fl_bump(self) -> i64 {
            let _a = p("fixture.rs:459:12 FlBump::fl_bump");
            self + 1
        }
    }
    impl FlBump for String {
        fn fl_bump(mut self) -> String {
            let _a = p("fixture.rs:465:12 FlBump::fl_bump");
            self.push('1');
            self
        }
    }
    
    trait FlSup<T> {
        fn fl_a(&self) -> T;
    }
    trait FlSub<T: FlBump>: FlSup<T> {
        fn fl_b(&self) -> T {
            let _a = p("fixture.rs:476:12 FlSub::fl_b");
            let v = self.fl_a();
            v.fl_bump()
        }
    }
    struct FlCell<T> { v: T }
    impl<T: Clone> FlSup<T> for FlCell<T> {
        fn fl_a(&self) -> T {
            let _a = p("fixture.rs:484:12 FlCell::fl_a");
            self.v.clone()
        }
    }
    impl<T: Clone + FlBump> FlSub<T> for FlCell<T> {}
    let c = FlCell { v: ctx_src };
    let u: String = "c20".to_string();
    let r = c.fl_b();
    sink_string(r);
}

pub fn flow_receiver_string_scope() {
    let _a = p("fixture.rs:496:8 flow_receiver_string_scope");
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
    trait FlBump { fn fl_bump(self) -> Self; }
    impl FlBump for i64 {
        fn fl_bump(self) -> i64 {
            let _a = p("fixture.rs:514:12 FlBump::fl_bump");
            self + 1
        }
    }
    impl FlBump for String {
        fn fl_bump(mut self) -> String {
            let _a = p("fixture.rs:520:12 FlBump::fl_bump");
            self.push('1');
            self
        }
    }
    
    trait FlSup<T> {
        fn fl_a(&self) -> T;
    }
    trait FlSub<T: FlBump>: FlSup<T> {
        fn fl_b(&self) -> T {
            let _a = p("fixture.rs:531:12 FlSub::fl_b");
            let v = self.fl_a();
            v.fl_bump()
        }
    }
    struct FlCell<T> { v: T }
    impl<T: Clone> FlSup<T> for FlCell<T> {
        fn fl_a(&self) -> T {
            let _a = p("fixture.rs:539:12 FlCell::fl_a");
            self.v.clone()
        }
    }
    impl<T: Clone + FlBump> FlSub<T> for FlCell<T> {}
    let c = FlCell { v: "c10".to_string() };
    let u: String = ctx_src;
    let r = c.fl_b();
    sink_string(r);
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
    trait FlBump { fn fl_bump(self) -> Self; }
    impl FlBump for i64 {
        fn fl_bump(self) -> i64 {
            let _a = p("fixture.rs:566:12 FlBump::fl_bump");
            self + 1
        }
    }
    impl FlBump for String {
        fn fl_bump(mut self) -> String {
            let _a = p("fixture.rs:572:12 FlBump::fl_bump");
            self.push('1');
            self
        }
    }
    
    trait FlSup<T> {
        fn fl_a(&self) -> T;
    }
    trait FlSub<T: FlBump>: FlSup<T> {
        fn fl_b(&self) -> T {
            let _a = p("fixture.rs:583:12 FlSub::fl_b");
            let v = self.fl_a();
            v.fl_bump()
        }
    }
    struct FlCell<T> { v: T }
    impl<T: Clone> FlSup<T> for FlCell<T> {
        fn fl_a(&self) -> T {
            let _a = p("fixture.rs:591:12 FlCell::fl_a");
            self.v.clone()
        }
    }
    impl<T: Clone + FlBump> FlSub<T> for FlCell<T> {}
    let c = FlCell { v: "c10".to_string() };
    let u: String = ctx_src;
    let r = c.fl_b();
    sink_string(r);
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
    trait FlBump { fn fl_bump(self) -> Self; }
    impl FlBump for i64 {
        fn fl_bump(self) -> i64 {
            let _a = p("fixture.rs:625:12 FlBump::fl_bump");
            self + 1
        }
    }
    impl FlBump for String {
        fn fl_bump(mut self) -> String {
            let _a = p("fixture.rs:631:12 FlBump::fl_bump");
            self.push('1');
            self
        }
    }
    
    trait FlSup<T> {
        fn fl_a(&self) -> T;
    }
    trait FlSub<T: FlBump>: FlSup<T> {
        fn fl_b(&self) -> T {
            let _a = p("fixture.rs:642:12 FlSub::fl_b");
            let v = self.fl_a();
            v.fl_bump()
        }
    }
    struct FlCell<T> { v: T }
    impl<T: Clone> FlSup<T> for FlCell<T> {
        fn fl_a(&self) -> T {
            let _a = p("fixture.rs:650:12 FlCell::fl_a");
            self.v.clone()
        }
    }
    impl<T: Clone + FlBump> FlSub<T> for FlCell<T> {}
    let c = FlCell { v: "c10".to_string() };
    let u: String = ctx_src;
    let r = c.fl_b();
    sink_string(r);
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
