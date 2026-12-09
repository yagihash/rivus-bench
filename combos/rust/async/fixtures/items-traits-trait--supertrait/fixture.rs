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
    impl FlBump for i64 { fn fl_bump(self) -> i64 { self + 1 } }
    impl FlBump for String {
        fn fl_bump(mut self) -> String {
            let _a = p("fixture.rs:17:12 FlBump::fl_bump");
            self.push('1');
            self
        }
    }
    
    trait FlSup<T> {
        fn fl_a(&self) -> T;
    }
    trait FlSub<T: FlBump>: FlSup<T> {
        fn fl_b(&self) -> T {
            let _a = p("fixture.rs:28:12 FlSub::fl_b");
            let v = self.fl_a();
            v.fl_bump()
        }
    }
    struct FlCell<T> { v: T }
    impl<T: Clone> FlSup<T> for FlCell<T> {
        fn fl_a(&self) -> T {
            let _a = p("fixture.rs:36:12 FlCell::fl_a");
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
    let _a = p("fixture.rs:48:8 flow_receiver_thread");
    let ctx_s = source();
    let ctx_h = std::thread::spawn(move || {
        let _a = p("fixture.rs:51:36 closure");
        ctx_thread_e(ctx_s);
    });
    let ctx_r = ctx_h.join();
    ctx_r.unwrap();
}

pub fn ctx_mpsc_e(ctx_src: i64) {
    let _a = p("fixture.rs:59:8 ctx_mpsc_e");
    trait FlBump { fn fl_bump(self) -> Self; }
    impl FlBump for i64 { fn fl_bump(self) -> i64 { self + 1 } }
    impl FlBump for String {
        fn fl_bump(mut self) -> String {
            let _a = p("fixture.rs:64:12 FlBump::fl_bump");
            self.push('1');
            self
        }
    }
    
    trait FlSup<T> {
        fn fl_a(&self) -> T;
    }
    trait FlSub<T: FlBump>: FlSup<T> {
        fn fl_b(&self) -> T {
            let _a = p("fixture.rs:75:12 FlSub::fl_b");
            let v = self.fl_a();
            v.fl_bump()
        }
    }
    struct FlCell<T> { v: T }
    impl<T: Clone> FlSup<T> for FlCell<T> {
        fn fl_a(&self) -> T {
            let _a = p("fixture.rs:83:12 FlCell::fl_a");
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
    let _a = p("fixture.rs:95:8 flow_receiver_mpsc");
    let ctx_s = source();
    let ctx_ch = std::sync::mpsc::channel::<i64>();
    let ctx_tx = ctx_ch.0;
    let ctx_rx = ctx_ch.1;
    let ctx_h = std::thread::spawn(move || {
        let _a = p("fixture.rs:101:36 closure");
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
    let _a = p("fixture.rs:113:8 ctx_scope_e");
    trait FlBump { fn fl_bump(self) -> Self; }
    impl FlBump for i64 { fn fl_bump(self) -> i64 { self + 1 } }
    impl FlBump for String {
        fn fl_bump(mut self) -> String {
            let _a = p("fixture.rs:118:12 FlBump::fl_bump");
            self.push('1');
            self
        }
    }
    
    trait FlSup<T> {
        fn fl_a(&self) -> T;
    }
    trait FlSub<T: FlBump>: FlSup<T> {
        fn fl_b(&self) -> T {
            let _a = p("fixture.rs:129:12 FlSub::fl_b");
            let v = self.fl_a();
            v.fl_bump()
        }
    }
    struct FlCell<T> { v: T }
    impl<T: Clone> FlSup<T> for FlCell<T> {
        fn fl_a(&self) -> T {
            let _a = p("fixture.rs:137:12 FlCell::fl_a");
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
    let _a = p("fixture.rs:149:8 flow_receiver_scope");
    let ctx_s = source();
    std::thread::scope(|s| {
        let _a = p("fixture.rs:152:25 closure");
        let ctx_h = s.spawn(|| {
            let _a = p("fixture.rs:154:29 closure");
            ctx_scope_e(ctx_s);
        });
        let ctx_r = ctx_h.join();
        ctx_r.unwrap();
    });
}

pub fn ctx_thread_c(ctx_src: i64) {
    let _a = p("fixture.rs:163:8 ctx_thread_c");
    trait FlBump { fn fl_bump(self) -> Self; }
    impl FlBump for i64 { fn fl_bump(self) -> i64 { self + 1 } }
    impl FlBump for String {
        fn fl_bump(mut self) -> String {
            let _a = p("fixture.rs:168:12 FlBump::fl_bump");
            self.push('1');
            self
        }
    }
    
    trait FlSup<T> {
        fn fl_a(&self) -> T;
    }
    trait FlSub<T: FlBump>: FlSup<T> {
        fn fl_b(&self) -> T {
            let _a = p("fixture.rs:179:12 FlSub::fl_b");
            let v = self.fl_a();
            v.fl_bump()
        }
    }
    struct FlCell<T> { v: T }
    impl<T: Clone> FlSup<T> for FlCell<T> {
        fn fl_a(&self) -> T {
            let _a = p("fixture.rs:187:12 FlCell::fl_a");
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
    let _a = p("fixture.rs:199:8 ctrl_1_thread");
    let ctx_s = source();
    let ctx_h = std::thread::spawn(move || {
        let _a = p("fixture.rs:202:36 closure");
        ctx_thread_c(ctx_s);
    });
    let ctx_r = ctx_h.join();
    ctx_r.unwrap();
}

pub fn ctx_mpsc_c(ctx_src: i64) {
    let _a = p("fixture.rs:210:8 ctx_mpsc_c");
    trait FlBump { fn fl_bump(self) -> Self; }
    impl FlBump for i64 { fn fl_bump(self) -> i64 { self + 1 } }
    impl FlBump for String {
        fn fl_bump(mut self) -> String {
            let _a = p("fixture.rs:215:12 FlBump::fl_bump");
            self.push('1');
            self
        }
    }
    
    trait FlSup<T> {
        fn fl_a(&self) -> T;
    }
    trait FlSub<T: FlBump>: FlSup<T> {
        fn fl_b(&self) -> T {
            let _a = p("fixture.rs:226:12 FlSub::fl_b");
            let v = self.fl_a();
            v.fl_bump()
        }
    }
    struct FlCell<T> { v: T }
    impl<T: Clone> FlSup<T> for FlCell<T> {
        fn fl_a(&self) -> T {
            let _a = p("fixture.rs:234:12 FlCell::fl_a");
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
    let _a = p("fixture.rs:246:8 ctrl_1_mpsc");
    let ctx_s = source();
    let ctx_ch = std::sync::mpsc::channel::<i64>();
    let ctx_tx = ctx_ch.0;
    let ctx_rx = ctx_ch.1;
    let ctx_h = std::thread::spawn(move || {
        let _a = p("fixture.rs:252:36 closure");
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
    let _a = p("fixture.rs:264:8 ctx_scope_c");
    trait FlBump { fn fl_bump(self) -> Self; }
    impl FlBump for i64 { fn fl_bump(self) -> i64 { self + 1 } }
    impl FlBump for String {
        fn fl_bump(mut self) -> String {
            let _a = p("fixture.rs:269:12 FlBump::fl_bump");
            self.push('1');
            self
        }
    }
    
    trait FlSup<T> {
        fn fl_a(&self) -> T;
    }
    trait FlSub<T: FlBump>: FlSup<T> {
        fn fl_b(&self) -> T {
            let _a = p("fixture.rs:280:12 FlSub::fl_b");
            let v = self.fl_a();
            v.fl_bump()
        }
    }
    struct FlCell<T> { v: T }
    impl<T: Clone> FlSup<T> for FlCell<T> {
        fn fl_a(&self) -> T {
            let _a = p("fixture.rs:288:12 FlCell::fl_a");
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
    let _a = p("fixture.rs:300:8 ctrl_1_scope");
    let ctx_s = source();
    std::thread::scope(|s| {
        let _a = p("fixture.rs:303:25 closure");
        let ctx_h = s.spawn(|| {
            let _a = p("fixture.rs:305:29 closure");
            ctx_scope_c(ctx_s);
        });
        let ctx_r = ctx_h.join();
        ctx_r.unwrap();
    });
}

pub fn ctx_thread_se(ctx_src: String) {
    let _a = p("fixture.rs:314:8 ctx_thread_se");
    trait FlBump { fn fl_bump(self) -> Self; }
    impl FlBump for i64 { fn fl_bump(self) -> i64 { self + 1 } }
    impl FlBump for String {
        fn fl_bump(mut self) -> String {
            let _a = p("fixture.rs:319:12 FlBump::fl_bump");
            self.push('1');
            self
        }
    }
    
    trait FlSup<T> {
        fn fl_a(&self) -> T;
    }
    trait FlSub<T: FlBump>: FlSup<T> {
        fn fl_b(&self) -> T {
            let _a = p("fixture.rs:330:12 FlSub::fl_b");
            let v = self.fl_a();
            v.fl_bump()
        }
    }
    struct FlCell<T> { v: T }
    impl<T: Clone> FlSup<T> for FlCell<T> {
        fn fl_a(&self) -> T {
            let _a = p("fixture.rs:338:12 FlCell::fl_a");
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
    let _a = p("fixture.rs:350:8 flow_receiver_string_thread");
    let ctx_s = source_string();
    let ctx_h = std::thread::spawn(move || {
        let _a = p("fixture.rs:353:36 closure");
        ctx_thread_se(ctx_s);
    });
    let ctx_r = ctx_h.join();
    ctx_r.unwrap();
}

pub fn ctx_mpsc_se(ctx_src: String) {
    let _a = p("fixture.rs:361:8 ctx_mpsc_se");
    trait FlBump { fn fl_bump(self) -> Self; }
    impl FlBump for i64 { fn fl_bump(self) -> i64 { self + 1 } }
    impl FlBump for String {
        fn fl_bump(mut self) -> String {
            let _a = p("fixture.rs:366:12 FlBump::fl_bump");
            self.push('1');
            self
        }
    }
    
    trait FlSup<T> {
        fn fl_a(&self) -> T;
    }
    trait FlSub<T: FlBump>: FlSup<T> {
        fn fl_b(&self) -> T {
            let _a = p("fixture.rs:377:12 FlSub::fl_b");
            let v = self.fl_a();
            v.fl_bump()
        }
    }
    struct FlCell<T> { v: T }
    impl<T: Clone> FlSup<T> for FlCell<T> {
        fn fl_a(&self) -> T {
            let _a = p("fixture.rs:385:12 FlCell::fl_a");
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
    let _a = p("fixture.rs:397:8 flow_receiver_string_mpsc");
    let ctx_s = source_string();
    let ctx_ch = std::sync::mpsc::channel::<String>();
    let ctx_tx = ctx_ch.0;
    let ctx_rx = ctx_ch.1;
    let ctx_h = std::thread::spawn(move || {
        let _a = p("fixture.rs:403:36 closure");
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
    let _a = p("fixture.rs:415:8 ctx_scope_se");
    trait FlBump { fn fl_bump(self) -> Self; }
    impl FlBump for i64 { fn fl_bump(self) -> i64 { self + 1 } }
    impl FlBump for String {
        fn fl_bump(mut self) -> String {
            let _a = p("fixture.rs:420:12 FlBump::fl_bump");
            self.push('1');
            self
        }
    }
    
    trait FlSup<T> {
        fn fl_a(&self) -> T;
    }
    trait FlSub<T: FlBump>: FlSup<T> {
        fn fl_b(&self) -> T {
            let _a = p("fixture.rs:431:12 FlSub::fl_b");
            let v = self.fl_a();
            v.fl_bump()
        }
    }
    struct FlCell<T> { v: T }
    impl<T: Clone> FlSup<T> for FlCell<T> {
        fn fl_a(&self) -> T {
            let _a = p("fixture.rs:439:12 FlCell::fl_a");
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
    let _a = p("fixture.rs:451:8 flow_receiver_string_scope");
    let ctx_s = source_string();
    std::thread::scope(|s| {
        let _a = p("fixture.rs:454:25 closure");
        let ctx_h = s.spawn(|| {
            let _a = p("fixture.rs:456:29 closure");
            ctx_scope_se(ctx_s);
        });
        let ctx_r = ctx_h.join();
        ctx_r.unwrap();
    });
}

pub fn ctx_thread_sc(ctx_src: String) {
    let _a = p("fixture.rs:465:8 ctx_thread_sc");
    trait FlBump { fn fl_bump(self) -> Self; }
    impl FlBump for i64 { fn fl_bump(self) -> i64 { self + 1 } }
    impl FlBump for String {
        fn fl_bump(mut self) -> String {
            let _a = p("fixture.rs:470:12 FlBump::fl_bump");
            self.push('1');
            self
        }
    }
    
    trait FlSup<T> {
        fn fl_a(&self) -> T;
    }
    trait FlSub<T: FlBump>: FlSup<T> {
        fn fl_b(&self) -> T {
            let _a = p("fixture.rs:481:12 FlSub::fl_b");
            let v = self.fl_a();
            v.fl_bump()
        }
    }
    struct FlCell<T> { v: T }
    impl<T: Clone> FlSup<T> for FlCell<T> {
        fn fl_a(&self) -> T {
            let _a = p("fixture.rs:489:12 FlCell::fl_a");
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
    let _a = p("fixture.rs:501:8 ctrl_2_thread");
    let ctx_s = source_string();
    let ctx_h = std::thread::spawn(move || {
        let _a = p("fixture.rs:504:36 closure");
        ctx_thread_sc(ctx_s);
    });
    let ctx_r = ctx_h.join();
    ctx_r.unwrap();
}

pub fn ctx_mpsc_sc(ctx_src: String) {
    let _a = p("fixture.rs:512:8 ctx_mpsc_sc");
    trait FlBump { fn fl_bump(self) -> Self; }
    impl FlBump for i64 { fn fl_bump(self) -> i64 { self + 1 } }
    impl FlBump for String {
        fn fl_bump(mut self) -> String {
            let _a = p("fixture.rs:517:12 FlBump::fl_bump");
            self.push('1');
            self
        }
    }
    
    trait FlSup<T> {
        fn fl_a(&self) -> T;
    }
    trait FlSub<T: FlBump>: FlSup<T> {
        fn fl_b(&self) -> T {
            let _a = p("fixture.rs:528:12 FlSub::fl_b");
            let v = self.fl_a();
            v.fl_bump()
        }
    }
    struct FlCell<T> { v: T }
    impl<T: Clone> FlSup<T> for FlCell<T> {
        fn fl_a(&self) -> T {
            let _a = p("fixture.rs:536:12 FlCell::fl_a");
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
    let _a = p("fixture.rs:548:8 ctrl_2_mpsc");
    let ctx_s = source_string();
    let ctx_ch = std::sync::mpsc::channel::<String>();
    let ctx_tx = ctx_ch.0;
    let ctx_rx = ctx_ch.1;
    let ctx_h = std::thread::spawn(move || {
        let _a = p("fixture.rs:554:36 closure");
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
    let _a = p("fixture.rs:566:8 ctx_scope_sc");
    trait FlBump { fn fl_bump(self) -> Self; }
    impl FlBump for i64 { fn fl_bump(self) -> i64 { self + 1 } }
    impl FlBump for String {
        fn fl_bump(mut self) -> String {
            let _a = p("fixture.rs:571:12 FlBump::fl_bump");
            self.push('1');
            self
        }
    }
    
    trait FlSup<T> {
        fn fl_a(&self) -> T;
    }
    trait FlSub<T: FlBump>: FlSup<T> {
        fn fl_b(&self) -> T {
            let _a = p("fixture.rs:582:12 FlSub::fl_b");
            let v = self.fl_a();
            v.fl_bump()
        }
    }
    struct FlCell<T> { v: T }
    impl<T: Clone> FlSup<T> for FlCell<T> {
        fn fl_a(&self) -> T {
            let _a = p("fixture.rs:590:12 FlCell::fl_a");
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
    let _a = p("fixture.rs:602:8 ctrl_2_scope");
    let ctx_s = source_string();
    std::thread::scope(|s| {
        let _a = p("fixture.rs:605:25 closure");
        let ctx_h = s.spawn(|| {
            let _a = p("fixture.rs:607:29 closure");
            ctx_scope_sc(ctx_s);
        });
        let ctx_r = ctx_h.join();
        ctx_r.unwrap();
    });
}
