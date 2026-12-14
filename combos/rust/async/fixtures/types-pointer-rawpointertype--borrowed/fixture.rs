use crate::rt::{p, t};

pub fn fixture() {
    let _a = p("fixture.rs:3:8 fixture");
    t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{sink, sink_string, source, source_string};

pub fn ctx_thread_e(ctx_src: i64) {
    let _a = p("fixture.rs:12:8 ctx_thread_e");
    trait FlAcc { fn fl_acc(&mut self, o: &Self); }
    impl FlAcc for i64 {
        fn fl_acc(&mut self, o: &i64) {
            let _a = p("fixture.rs:16:12 FlAcc::fl_acc");
            *self += *o;
        }
    }
    impl FlAcc for String {
        fn fl_acc(&mut self, o: &String) {
            let _a = p("fixture.rs:22:12 FlAcc::fl_acc");
            self.push_str(o);
        }
    }
    let a: i64 = ctx_src;
    let mut m: i64 = 20;
    let u: i64 = 30;
    let r = &a as *const i64;
    let w = &mut m as *mut i64;
    unsafe {
        (*w).fl_acc(&*r);
    }
    sink(m);
}

pub fn flow_read_shared_thread() {
    let _a = p("fixture.rs:38:8 flow_read_shared_thread");
    let ctx_s = source();
    let ctx_h = std::thread::spawn(move || {
        let _a = p("fixture.rs:41:36 closure");
        ctx_thread_e(ctx_s);
    });
    let ctx_r = ctx_h.join();
    ctx_r.unwrap();
}

pub fn ctx_mpsc_e(ctx_src: i64) {
    let _a = p("fixture.rs:49:8 ctx_mpsc_e");
    trait FlAcc { fn fl_acc(&mut self, o: &Self); }
    impl FlAcc for i64 {
        fn fl_acc(&mut self, o: &i64) {
            let _a = p("fixture.rs:53:12 FlAcc::fl_acc");
            *self += *o;
        }
    }
    impl FlAcc for String {
        fn fl_acc(&mut self, o: &String) {
            let _a = p("fixture.rs:59:12 FlAcc::fl_acc");
            self.push_str(o);
        }
    }
    let a: i64 = ctx_src;
    let mut m: i64 = 20;
    let u: i64 = 30;
    let r = &a as *const i64;
    let w = &mut m as *mut i64;
    unsafe {
        (*w).fl_acc(&*r);
    }
    sink(m);
}

pub fn flow_read_shared_mpsc() {
    let _a = p("fixture.rs:75:8 flow_read_shared_mpsc");
    let ctx_s = source();
    let ctx_ch = std::sync::mpsc::channel::<i64>();
    let ctx_tx = ctx_ch.0;
    let ctx_rx = ctx_ch.1;
    let ctx_h = std::thread::spawn(move || {
        let _a = p("fixture.rs:81:36 closure");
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
    let _a = p("fixture.rs:93:8 ctx_scope_e");
    trait FlAcc { fn fl_acc(&mut self, o: &Self); }
    impl FlAcc for i64 {
        fn fl_acc(&mut self, o: &i64) {
            let _a = p("fixture.rs:97:12 FlAcc::fl_acc");
            *self += *o;
        }
    }
    impl FlAcc for String {
        fn fl_acc(&mut self, o: &String) {
            let _a = p("fixture.rs:103:12 FlAcc::fl_acc");
            self.push_str(o);
        }
    }
    let a: i64 = ctx_src;
    let mut m: i64 = 20;
    let u: i64 = 30;
    let r = &a as *const i64;
    let w = &mut m as *mut i64;
    unsafe {
        (*w).fl_acc(&*r);
    }
    sink(m);
}

pub fn flow_read_shared_scope() {
    let _a = p("fixture.rs:119:8 flow_read_shared_scope");
    let ctx_s = source();
    std::thread::scope(|s| {
        let _a = p("fixture.rs:122:25 closure");
        let ctx_h = s.spawn(|| {
            let _a = p("fixture.rs:124:29 closure");
            ctx_scope_e(ctx_s);
        });
        let ctx_r = ctx_h.join();
        ctx_r.unwrap();
    });
}

pub fn ctx_thread_c(ctx_src: i64) {
    let _a = p("fixture.rs:133:8 ctx_thread_c");
    trait FlAcc { fn fl_acc(&mut self, o: &Self); }
    impl FlAcc for i64 {
        fn fl_acc(&mut self, o: &i64) {
            let _a = p("fixture.rs:137:12 FlAcc::fl_acc");
            *self += *o;
        }
    }
    impl FlAcc for String {
        fn fl_acc(&mut self, o: &String) {
            let _a = p("fixture.rs:143:12 FlAcc::fl_acc");
            self.push_str(o);
        }
    }
    let a: i64 = 10;
    let mut m: i64 = 20;
    let u: i64 = ctx_src;
    let r = &a as *const i64;
    let w = &mut m as *mut i64;
    unsafe {
        (*w).fl_acc(&*r);
    }
    sink(m);
}

pub fn ctrl_1_thread() {
    let _a = p("fixture.rs:159:8 ctrl_1_thread");
    let ctx_s = source();
    let ctx_h = std::thread::spawn(move || {
        let _a = p("fixture.rs:162:36 closure");
        ctx_thread_c(ctx_s);
    });
    let ctx_r = ctx_h.join();
    ctx_r.unwrap();
}

pub fn ctx_mpsc_c(ctx_src: i64) {
    let _a = p("fixture.rs:170:8 ctx_mpsc_c");
    trait FlAcc { fn fl_acc(&mut self, o: &Self); }
    impl FlAcc for i64 {
        fn fl_acc(&mut self, o: &i64) {
            let _a = p("fixture.rs:174:12 FlAcc::fl_acc");
            *self += *o;
        }
    }
    impl FlAcc for String {
        fn fl_acc(&mut self, o: &String) {
            let _a = p("fixture.rs:180:12 FlAcc::fl_acc");
            self.push_str(o);
        }
    }
    let a: i64 = 10;
    let mut m: i64 = 20;
    let u: i64 = ctx_src;
    let r = &a as *const i64;
    let w = &mut m as *mut i64;
    unsafe {
        (*w).fl_acc(&*r);
    }
    sink(m);
}

pub fn ctrl_1_mpsc() {
    let _a = p("fixture.rs:196:8 ctrl_1_mpsc");
    let ctx_s = source();
    let ctx_ch = std::sync::mpsc::channel::<i64>();
    let ctx_tx = ctx_ch.0;
    let ctx_rx = ctx_ch.1;
    let ctx_h = std::thread::spawn(move || {
        let _a = p("fixture.rs:202:36 closure");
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
    let _a = p("fixture.rs:214:8 ctx_scope_c");
    trait FlAcc { fn fl_acc(&mut self, o: &Self); }
    impl FlAcc for i64 {
        fn fl_acc(&mut self, o: &i64) {
            let _a = p("fixture.rs:218:12 FlAcc::fl_acc");
            *self += *o;
        }
    }
    impl FlAcc for String {
        fn fl_acc(&mut self, o: &String) {
            let _a = p("fixture.rs:224:12 FlAcc::fl_acc");
            self.push_str(o);
        }
    }
    let a: i64 = 10;
    let mut m: i64 = 20;
    let u: i64 = ctx_src;
    let r = &a as *const i64;
    let w = &mut m as *mut i64;
    unsafe {
        (*w).fl_acc(&*r);
    }
    sink(m);
}

pub fn ctrl_1_scope() {
    let _a = p("fixture.rs:240:8 ctrl_1_scope");
    let ctx_s = source();
    std::thread::scope(|s| {
        let _a = p("fixture.rs:243:25 closure");
        let ctx_h = s.spawn(|| {
            let _a = p("fixture.rs:245:29 closure");
            ctx_scope_c(ctx_s);
        });
        let ctx_r = ctx_h.join();
        ctx_r.unwrap();
    });
}

pub fn ctx_thread_se(ctx_src: String) {
    let _a = p("fixture.rs:254:8 ctx_thread_se");
    trait FlAcc { fn fl_acc(&mut self, o: &Self); }
    impl FlAcc for i64 {
        fn fl_acc(&mut self, o: &i64) {
            let _a = p("fixture.rs:258:12 FlAcc::fl_acc");
            *self += *o;
        }
    }
    impl FlAcc for String {
        fn fl_acc(&mut self, o: &String) {
            let _a = p("fixture.rs:264:12 FlAcc::fl_acc");
            self.push_str(o);
        }
    }
    let a: String = ctx_src;
    let mut m: String = "c20".to_string();
    let u: String = "c30".to_string();
    let r = &a as *const String;
    let w = &mut m as *mut String;
    unsafe {
        (*w).fl_acc(&*r);
    }
    sink_string(m);
}

pub fn flow_read_shared_string_thread() {
    let _a = p("fixture.rs:280:8 flow_read_shared_string_thread");
    let ctx_s = source_string();
    let ctx_h = std::thread::spawn(move || {
        let _a = p("fixture.rs:283:36 closure");
        ctx_thread_se(ctx_s);
    });
    let ctx_r = ctx_h.join();
    ctx_r.unwrap();
}

pub fn ctx_mpsc_se(ctx_src: String) {
    let _a = p("fixture.rs:291:8 ctx_mpsc_se");
    trait FlAcc { fn fl_acc(&mut self, o: &Self); }
    impl FlAcc for i64 {
        fn fl_acc(&mut self, o: &i64) {
            let _a = p("fixture.rs:295:12 FlAcc::fl_acc");
            *self += *o;
        }
    }
    impl FlAcc for String {
        fn fl_acc(&mut self, o: &String) {
            let _a = p("fixture.rs:301:12 FlAcc::fl_acc");
            self.push_str(o);
        }
    }
    let a: String = ctx_src;
    let mut m: String = "c20".to_string();
    let u: String = "c30".to_string();
    let r = &a as *const String;
    let w = &mut m as *mut String;
    unsafe {
        (*w).fl_acc(&*r);
    }
    sink_string(m);
}

pub fn flow_read_shared_string_mpsc() {
    let _a = p("fixture.rs:317:8 flow_read_shared_string_mpsc");
    let ctx_s = source_string();
    let ctx_ch = std::sync::mpsc::channel::<String>();
    let ctx_tx = ctx_ch.0;
    let ctx_rx = ctx_ch.1;
    let ctx_h = std::thread::spawn(move || {
        let _a = p("fixture.rs:323:36 closure");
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
    let _a = p("fixture.rs:335:8 ctx_scope_se");
    trait FlAcc { fn fl_acc(&mut self, o: &Self); }
    impl FlAcc for i64 {
        fn fl_acc(&mut self, o: &i64) {
            let _a = p("fixture.rs:339:12 FlAcc::fl_acc");
            *self += *o;
        }
    }
    impl FlAcc for String {
        fn fl_acc(&mut self, o: &String) {
            let _a = p("fixture.rs:345:12 FlAcc::fl_acc");
            self.push_str(o);
        }
    }
    let a: String = ctx_src;
    let mut m: String = "c20".to_string();
    let u: String = "c30".to_string();
    let r = &a as *const String;
    let w = &mut m as *mut String;
    unsafe {
        (*w).fl_acc(&*r);
    }
    sink_string(m);
}

pub fn flow_read_shared_string_scope() {
    let _a = p("fixture.rs:361:8 flow_read_shared_string_scope");
    let ctx_s = source_string();
    std::thread::scope(|s| {
        let _a = p("fixture.rs:364:25 closure");
        let ctx_h = s.spawn(|| {
            let _a = p("fixture.rs:366:29 closure");
            ctx_scope_se(ctx_s);
        });
        let ctx_r = ctx_h.join();
        ctx_r.unwrap();
    });
}

pub fn ctx_thread_sc(ctx_src: String) {
    let _a = p("fixture.rs:375:8 ctx_thread_sc");
    trait FlAcc { fn fl_acc(&mut self, o: &Self); }
    impl FlAcc for i64 {
        fn fl_acc(&mut self, o: &i64) {
            let _a = p("fixture.rs:379:12 FlAcc::fl_acc");
            *self += *o;
        }
    }
    impl FlAcc for String {
        fn fl_acc(&mut self, o: &String) {
            let _a = p("fixture.rs:385:12 FlAcc::fl_acc");
            self.push_str(o);
        }
    }
    let a: String = "c10".to_string();
    let mut m: String = "c20".to_string();
    let u: String = ctx_src;
    let r = &a as *const String;
    let w = &mut m as *mut String;
    unsafe {
        (*w).fl_acc(&*r);
    }
    sink_string(m);
}

pub fn ctrl_2_thread() {
    let _a = p("fixture.rs:401:8 ctrl_2_thread");
    let ctx_s = source_string();
    let ctx_h = std::thread::spawn(move || {
        let _a = p("fixture.rs:404:36 closure");
        ctx_thread_sc(ctx_s);
    });
    let ctx_r = ctx_h.join();
    ctx_r.unwrap();
}

pub fn ctx_mpsc_sc(ctx_src: String) {
    let _a = p("fixture.rs:412:8 ctx_mpsc_sc");
    trait FlAcc { fn fl_acc(&mut self, o: &Self); }
    impl FlAcc for i64 {
        fn fl_acc(&mut self, o: &i64) {
            let _a = p("fixture.rs:416:12 FlAcc::fl_acc");
            *self += *o;
        }
    }
    impl FlAcc for String {
        fn fl_acc(&mut self, o: &String) {
            let _a = p("fixture.rs:422:12 FlAcc::fl_acc");
            self.push_str(o);
        }
    }
    let a: String = "c10".to_string();
    let mut m: String = "c20".to_string();
    let u: String = ctx_src;
    let r = &a as *const String;
    let w = &mut m as *mut String;
    unsafe {
        (*w).fl_acc(&*r);
    }
    sink_string(m);
}

pub fn ctrl_2_mpsc() {
    let _a = p("fixture.rs:438:8 ctrl_2_mpsc");
    let ctx_s = source_string();
    let ctx_ch = std::sync::mpsc::channel::<String>();
    let ctx_tx = ctx_ch.0;
    let ctx_rx = ctx_ch.1;
    let ctx_h = std::thread::spawn(move || {
        let _a = p("fixture.rs:444:36 closure");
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
    let _a = p("fixture.rs:456:8 ctx_scope_sc");
    trait FlAcc { fn fl_acc(&mut self, o: &Self); }
    impl FlAcc for i64 {
        fn fl_acc(&mut self, o: &i64) {
            let _a = p("fixture.rs:460:12 FlAcc::fl_acc");
            *self += *o;
        }
    }
    impl FlAcc for String {
        fn fl_acc(&mut self, o: &String) {
            let _a = p("fixture.rs:466:12 FlAcc::fl_acc");
            self.push_str(o);
        }
    }
    let a: String = "c10".to_string();
    let mut m: String = "c20".to_string();
    let u: String = ctx_src;
    let r = &a as *const String;
    let w = &mut m as *mut String;
    unsafe {
        (*w).fl_acc(&*r);
    }
    sink_string(m);
}

pub fn ctrl_2_scope() {
    let _a = p("fixture.rs:482:8 ctrl_2_scope");
    let ctx_s = source_string();
    std::thread::scope(|s| {
        let _a = p("fixture.rs:485:25 closure");
        let ctx_h = s.spawn(|| {
            let _a = p("fixture.rs:487:29 closure");
            ctx_scope_sc(ctx_s);
        });
        let ctx_r = ctx_h.join();
        ctx_r.unwrap();
    });
}
