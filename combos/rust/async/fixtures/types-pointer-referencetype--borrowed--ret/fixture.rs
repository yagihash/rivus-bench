use crate::rt::{p, t};

pub fn fixture() {
    let _a = p("fixture.rs:3:8 fixture");
    t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{sink, source};

pub fn ctx_thread_e(ctx_src: i64) -> i64 {
    let _a = p("fixture.rs:12:8 ctx_thread_e");
    trait FlAcc { fn fl_acc(&mut self, o: &Self); }
    impl FlAcc for i64 { fn fl_acc(&mut self, o: &i64) { *self += *o; } }
    impl FlAcc for String {
        fn fl_acc(&mut self, o: &String) {
            let _a = p("fixture.rs:17:12 FlAcc::fl_acc");
            self.push_str(o);
        }
    }
    let a: i64 = ctx_src;
    let mut m: i64 = 20;
    let u: i64 = 30;
    let r = &a;
    let w = &mut m;
    (*w).fl_acc(&*r);
    m
}

pub fn flow_read_shared_thread() {
    let _a = p("fixture.rs:31:8 flow_read_shared_thread");
    let ctx_s = source();
    let ctx_h = std::thread::spawn(move || -> i64 {
        let _a = p("fixture.rs:34:36 closure");
        ctx_thread_e(ctx_s)
    });
    let ctx_j = ctx_h.join();
    let ctx_r = ctx_j.unwrap();
    sink(ctx_r);
}

pub fn ctx_mpsc_e(ctx_src: i64) -> i64 {
    let _a = p("fixture.rs:43:8 ctx_mpsc_e");
    trait FlAcc { fn fl_acc(&mut self, o: &Self); }
    impl FlAcc for i64 { fn fl_acc(&mut self, o: &i64) { *self += *o; } }
    impl FlAcc for String {
        fn fl_acc(&mut self, o: &String) {
            let _a = p("fixture.rs:48:12 FlAcc::fl_acc");
            self.push_str(o);
        }
    }
    let a: i64 = ctx_src;
    let mut m: i64 = 20;
    let u: i64 = 30;
    let r = &a;
    let w = &mut m;
    (*w).fl_acc(&*r);
    m
}

pub fn flow_read_shared_mpsc() {
    let _a = p("fixture.rs:62:8 flow_read_shared_mpsc");
    let ctx_s = source();
    let ctx_ch = std::sync::mpsc::channel::<i64>();
    let ctx_tx = ctx_ch.0;
    let ctx_rx = ctx_ch.1;
    let ctx_h = std::thread::spawn(move || {
        let _a = p("fixture.rs:68:36 closure");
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
    let _a = p("fixture.rs:81:8 ctx_scope_e");
    trait FlAcc { fn fl_acc(&mut self, o: &Self); }
    impl FlAcc for i64 { fn fl_acc(&mut self, o: &i64) { *self += *o; } }
    impl FlAcc for String {
        fn fl_acc(&mut self, o: &String) {
            let _a = p("fixture.rs:86:12 FlAcc::fl_acc");
            self.push_str(o);
        }
    }
    let a: i64 = ctx_src;
    let mut m: i64 = 20;
    let u: i64 = 30;
    let r = &a;
    let w = &mut m;
    (*w).fl_acc(&*r);
    m
}

pub fn flow_read_shared_scope() {
    let _a = p("fixture.rs:100:8 flow_read_shared_scope");
    let ctx_s = source();
    let ctx_r = std::thread::scope(|s| -> i64 {
        let _a = p("fixture.rs:103:37 closure");
        let ctx_h = s.spawn(|| -> i64 {
            let _a = p("fixture.rs:105:29 closure");
            ctx_scope_e(ctx_s)
        });
        let ctx_j = ctx_h.join();
        ctx_j.unwrap()
    });
    sink(ctx_r);
}

pub fn ctx_thread_c(ctx_src: i64) -> i64 {
    let _a = p("fixture.rs:115:8 ctx_thread_c");
    trait FlAcc { fn fl_acc(&mut self, o: &Self); }
    impl FlAcc for i64 { fn fl_acc(&mut self, o: &i64) { *self += *o; } }
    impl FlAcc for String {
        fn fl_acc(&mut self, o: &String) {
            let _a = p("fixture.rs:120:12 FlAcc::fl_acc");
            self.push_str(o);
        }
    }
    let a: i64 = 10;
    let mut m: i64 = 20;
    let u: i64 = ctx_src;
    let r = &a;
    let w = &mut m;
    (*w).fl_acc(&*r);
    m
}

pub fn ctrl_1_thread() {
    let _a = p("fixture.rs:134:8 ctrl_1_thread");
    let ctx_s = source();
    let ctx_h = std::thread::spawn(move || -> i64 {
        let _a = p("fixture.rs:137:36 closure");
        ctx_thread_c(ctx_s)
    });
    let ctx_j = ctx_h.join();
    let ctx_r = ctx_j.unwrap();
    sink(ctx_r);
}

pub fn ctx_mpsc_c(ctx_src: i64) -> i64 {
    let _a = p("fixture.rs:146:8 ctx_mpsc_c");
    trait FlAcc { fn fl_acc(&mut self, o: &Self); }
    impl FlAcc for i64 { fn fl_acc(&mut self, o: &i64) { *self += *o; } }
    impl FlAcc for String {
        fn fl_acc(&mut self, o: &String) {
            let _a = p("fixture.rs:151:12 FlAcc::fl_acc");
            self.push_str(o);
        }
    }
    let a: i64 = 10;
    let mut m: i64 = 20;
    let u: i64 = ctx_src;
    let r = &a;
    let w = &mut m;
    (*w).fl_acc(&*r);
    m
}

pub fn ctrl_1_mpsc() {
    let _a = p("fixture.rs:165:8 ctrl_1_mpsc");
    let ctx_s = source();
    let ctx_ch = std::sync::mpsc::channel::<i64>();
    let ctx_tx = ctx_ch.0;
    let ctx_rx = ctx_ch.1;
    let ctx_h = std::thread::spawn(move || {
        let _a = p("fixture.rs:171:36 closure");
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
    let _a = p("fixture.rs:184:8 ctx_scope_c");
    trait FlAcc { fn fl_acc(&mut self, o: &Self); }
    impl FlAcc for i64 { fn fl_acc(&mut self, o: &i64) { *self += *o; } }
    impl FlAcc for String {
        fn fl_acc(&mut self, o: &String) {
            let _a = p("fixture.rs:189:12 FlAcc::fl_acc");
            self.push_str(o);
        }
    }
    let a: i64 = 10;
    let mut m: i64 = 20;
    let u: i64 = ctx_src;
    let r = &a;
    let w = &mut m;
    (*w).fl_acc(&*r);
    m
}

pub fn ctrl_1_scope() {
    let _a = p("fixture.rs:203:8 ctrl_1_scope");
    let ctx_s = source();
    let ctx_r = std::thread::scope(|s| -> i64 {
        let _a = p("fixture.rs:206:37 closure");
        let ctx_h = s.spawn(|| -> i64 {
            let _a = p("fixture.rs:208:29 closure");
            ctx_scope_c(ctx_s)
        });
        let ctx_j = ctx_h.join();
        ctx_j.unwrap()
    });
    sink(ctx_r);
}
