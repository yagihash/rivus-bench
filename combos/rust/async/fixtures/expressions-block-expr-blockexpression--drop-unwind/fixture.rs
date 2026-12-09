use crate::rt::{p, t};

pub fn fixture() {
    let _a = p("fixture.rs:3:8 fixture");
    t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{sink, sink_string, source, source_string};

pub fn ctx_thread_i(ctx_src: i64) {
    let _a = p("fixture.rs:12:8 ctx_thread_i");
    trait Acc: Default { fn acc(&self, v: &Self) -> Self; }
    impl Acc for i64 {
        fn acc(&self, v: &i64) -> i64 {
            let _a = p("fixture.rs:16:12 acc");
            self * 100000 + v
        }
    }
    impl Acc for String {
        fn acc(&self, v: &String) -> String {
            let _a = p("fixture.rs:22:12 acc");
            format!("{}{}", self, v)
        }
    }
    struct Gd<'a, T: Acc> {
        v: T,
        log: &'a std::cell::Cell<T>,
    }
    
    impl<T: Acc> Drop for Gd<'_, T> {
        fn drop(&mut self) {
            let _a = p("fixture.rs:33:12 drop");
            let o = self.log.take();
            let n = o.acc(&self.v);
            self.log.set(n);
        }
    }
    let z: i64 = 0;
    let log = std::cell::Cell::new(z);
    let b = Gd { v: 20, log: &log };
    let risky = std::panic::AssertUnwindSafe(|| {
        let _a = p("fixture.rs:43:46 closure");
        let _g = Gd { v: ctx_src, log: &log };
        panic!("unwinding");
    });
    let _ = std::panic::catch_unwind(risky);
    let r = log.take();
    sink(r);
    let _ = &b;
}

pub fn flow_unwind_thread() {
    let _a = p("fixture.rs:54:8 flow_unwind_thread");
    let ctx_s = source();
    let ctx_h = std::thread::spawn(move || {
        let _a = p("fixture.rs:57:36 closure");
        ctx_thread_i(ctx_s);
    });
    let ctx_r = ctx_h.join();
    ctx_r.unwrap();
}

pub fn ctx_mpsc_i(ctx_src: i64) {
    let _a = p("fixture.rs:65:8 ctx_mpsc_i");
    trait Acc: Default { fn acc(&self, v: &Self) -> Self; }
    impl Acc for i64 {
        fn acc(&self, v: &i64) -> i64 {
            let _a = p("fixture.rs:69:12 acc");
            self * 100000 + v
        }
    }
    impl Acc for String {
        fn acc(&self, v: &String) -> String {
            let _a = p("fixture.rs:75:12 acc");
            format!("{}{}", self, v)
        }
    }
    struct Gd<'a, T: Acc> {
        v: T,
        log: &'a std::cell::Cell<T>,
    }
    
    impl<T: Acc> Drop for Gd<'_, T> {
        fn drop(&mut self) {
            let _a = p("fixture.rs:86:12 drop");
            let o = self.log.take();
            let n = o.acc(&self.v);
            self.log.set(n);
        }
    }
    let z: i64 = 0;
    let log = std::cell::Cell::new(z);
    let b = Gd { v: 20, log: &log };
    let risky = std::panic::AssertUnwindSafe(|| {
        let _a = p("fixture.rs:96:46 closure");
        let _g = Gd { v: ctx_src, log: &log };
        panic!("unwinding");
    });
    let _ = std::panic::catch_unwind(risky);
    let r = log.take();
    sink(r);
    let _ = &b;
}

pub fn flow_unwind_mpsc() {
    let _a = p("fixture.rs:107:8 flow_unwind_mpsc");
    let ctx_s = source();
    let ctx_ch = std::sync::mpsc::channel::<i64>();
    let ctx_tx = ctx_ch.0;
    let ctx_rx = ctx_ch.1;
    let ctx_h = std::thread::spawn(move || {
        let _a = p("fixture.rs:113:36 closure");
        let ctx_sent = ctx_tx.send(ctx_s);
        ctx_sent.unwrap();
    });
    let ctx_got = ctx_rx.recv();
    let ctx_v = ctx_got.unwrap();
    let ctx_r = ctx_h.join();
    ctx_r.unwrap();
    ctx_mpsc_i(ctx_v);
}

pub fn ctx_scope_i(ctx_src: i64) {
    let _a = p("fixture.rs:125:8 ctx_scope_i");
    trait Acc: Default { fn acc(&self, v: &Self) -> Self; }
    impl Acc for i64 {
        fn acc(&self, v: &i64) -> i64 {
            let _a = p("fixture.rs:129:12 acc");
            self * 100000 + v
        }
    }
    impl Acc for String {
        fn acc(&self, v: &String) -> String {
            let _a = p("fixture.rs:135:12 acc");
            format!("{}{}", self, v)
        }
    }
    struct Gd<'a, T: Acc> {
        v: T,
        log: &'a std::cell::Cell<T>,
    }
    
    impl<T: Acc> Drop for Gd<'_, T> {
        fn drop(&mut self) {
            let _a = p("fixture.rs:146:12 drop");
            let o = self.log.take();
            let n = o.acc(&self.v);
            self.log.set(n);
        }
    }
    let z: i64 = 0;
    let log = std::cell::Cell::new(z);
    let b = Gd { v: 20, log: &log };
    let risky = std::panic::AssertUnwindSafe(|| {
        let _a = p("fixture.rs:156:46 closure");
        let _g = Gd { v: ctx_src, log: &log };
        panic!("unwinding");
    });
    let _ = std::panic::catch_unwind(risky);
    let r = log.take();
    sink(r);
    let _ = &b;
}

pub fn flow_unwind_scope() {
    let _a = p("fixture.rs:167:8 flow_unwind_scope");
    let ctx_s = source();
    std::thread::scope(|s| {
        let _a = p("fixture.rs:170:25 closure");
        let ctx_h = s.spawn(|| {
            let _a = p("fixture.rs:172:29 closure");
            ctx_scope_i(ctx_s);
        });
        let ctx_r = ctx_h.join();
        ctx_r.unwrap();
    });
}

pub fn ctx_thread_c(ctx_src: i64) {
    let _a = p("fixture.rs:181:8 ctx_thread_c");
    trait Acc: Default { fn acc(&self, v: &Self) -> Self; }
    impl Acc for i64 {
        fn acc(&self, v: &i64) -> i64 {
            let _a = p("fixture.rs:185:12 acc");
            self * 100000 + v
        }
    }
    impl Acc for String {
        fn acc(&self, v: &String) -> String {
            let _a = p("fixture.rs:191:12 acc");
            format!("{}{}", self, v)
        }
    }
    struct Gd<'a, T: Acc> {
        v: T,
        log: &'a std::cell::Cell<T>,
    }
    
    impl<T: Acc> Drop for Gd<'_, T> {
        fn drop(&mut self) {
            let _a = p("fixture.rs:202:12 drop");
            let o = self.log.take();
            let n = o.acc(&self.v);
            self.log.set(n);
        }
    }
    let z: i64 = 0;
    let log = std::cell::Cell::new(z);
    let b = Gd { v: ctx_src, log: &log };
    let risky = std::panic::AssertUnwindSafe(|| {
        let _a = p("fixture.rs:212:46 closure");
        let _g = Gd { v: 10, log: &log };
        panic!("unwinding");
    });
    let _ = std::panic::catch_unwind(risky);
    let r = log.take();
    sink(r);
    let _ = &b;
}

pub fn ctrl_1_thread() {
    let _a = p("fixture.rs:223:8 ctrl_1_thread");
    let ctx_s = source();
    let ctx_h = std::thread::spawn(move || {
        let _a = p("fixture.rs:226:36 closure");
        ctx_thread_c(ctx_s);
    });
    let ctx_r = ctx_h.join();
    ctx_r.unwrap();
}

pub fn ctx_mpsc_c(ctx_src: i64) {
    let _a = p("fixture.rs:234:8 ctx_mpsc_c");
    trait Acc: Default { fn acc(&self, v: &Self) -> Self; }
    impl Acc for i64 {
        fn acc(&self, v: &i64) -> i64 {
            let _a = p("fixture.rs:238:12 acc");
            self * 100000 + v
        }
    }
    impl Acc for String {
        fn acc(&self, v: &String) -> String {
            let _a = p("fixture.rs:244:12 acc");
            format!("{}{}", self, v)
        }
    }
    struct Gd<'a, T: Acc> {
        v: T,
        log: &'a std::cell::Cell<T>,
    }
    
    impl<T: Acc> Drop for Gd<'_, T> {
        fn drop(&mut self) {
            let _a = p("fixture.rs:255:12 drop");
            let o = self.log.take();
            let n = o.acc(&self.v);
            self.log.set(n);
        }
    }
    let z: i64 = 0;
    let log = std::cell::Cell::new(z);
    let b = Gd { v: ctx_src, log: &log };
    let risky = std::panic::AssertUnwindSafe(|| {
        let _a = p("fixture.rs:265:46 closure");
        let _g = Gd { v: 10, log: &log };
        panic!("unwinding");
    });
    let _ = std::panic::catch_unwind(risky);
    let r = log.take();
    sink(r);
    let _ = &b;
}

pub fn ctrl_1_mpsc() {
    let _a = p("fixture.rs:276:8 ctrl_1_mpsc");
    let ctx_s = source();
    let ctx_ch = std::sync::mpsc::channel::<i64>();
    let ctx_tx = ctx_ch.0;
    let ctx_rx = ctx_ch.1;
    let ctx_h = std::thread::spawn(move || {
        let _a = p("fixture.rs:282:36 closure");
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
    let _a = p("fixture.rs:294:8 ctx_scope_c");
    trait Acc: Default { fn acc(&self, v: &Self) -> Self; }
    impl Acc for i64 {
        fn acc(&self, v: &i64) -> i64 {
            let _a = p("fixture.rs:298:12 acc");
            self * 100000 + v
        }
    }
    impl Acc for String {
        fn acc(&self, v: &String) -> String {
            let _a = p("fixture.rs:304:12 acc");
            format!("{}{}", self, v)
        }
    }
    struct Gd<'a, T: Acc> {
        v: T,
        log: &'a std::cell::Cell<T>,
    }
    
    impl<T: Acc> Drop for Gd<'_, T> {
        fn drop(&mut self) {
            let _a = p("fixture.rs:315:12 drop");
            let o = self.log.take();
            let n = o.acc(&self.v);
            self.log.set(n);
        }
    }
    let z: i64 = 0;
    let log = std::cell::Cell::new(z);
    let b = Gd { v: ctx_src, log: &log };
    let risky = std::panic::AssertUnwindSafe(|| {
        let _a = p("fixture.rs:325:46 closure");
        let _g = Gd { v: 10, log: &log };
        panic!("unwinding");
    });
    let _ = std::panic::catch_unwind(risky);
    let r = log.take();
    sink(r);
    let _ = &b;
}

pub fn ctrl_1_scope() {
    let _a = p("fixture.rs:336:8 ctrl_1_scope");
    let ctx_s = source();
    std::thread::scope(|s| {
        let _a = p("fixture.rs:339:25 closure");
        let ctx_h = s.spawn(|| {
            let _a = p("fixture.rs:341:29 closure");
            ctx_scope_c(ctx_s);
        });
        let ctx_r = ctx_h.join();
        ctx_r.unwrap();
    });
}

pub fn ctx_thread_si(ctx_src: String) {
    let _a = p("fixture.rs:350:8 ctx_thread_si");
    trait Acc: Default { fn acc(&self, v: &Self) -> Self; }
    impl Acc for i64 {
        fn acc(&self, v: &i64) -> i64 {
            let _a = p("fixture.rs:354:12 acc");
            self * 100000 + v
        }
    }
    impl Acc for String {
        fn acc(&self, v: &String) -> String {
            let _a = p("fixture.rs:360:12 acc");
            format!("{}{}", self, v)
        }
    }
    struct Gd<'a, T: Acc> {
        v: T,
        log: &'a std::cell::Cell<T>,
    }
    
    impl<T: Acc> Drop for Gd<'_, T> {
        fn drop(&mut self) {
            let _a = p("fixture.rs:371:12 drop");
            let o = self.log.take();
            let n = o.acc(&self.v);
            self.log.set(n);
        }
    }
    let z: String = String::new();
    let log = std::cell::Cell::new(z);
    let b = Gd { v: "c20".to_string(), log: &log };
    let risky = std::panic::AssertUnwindSafe(|| {
        let _a = p("fixture.rs:381:46 closure");
        let _g = Gd { v: ctx_src, log: &log };
        panic!("unwinding");
    });
    let _ = std::panic::catch_unwind(risky);
    let r = log.take();
    sink_string(r);
    let _ = &b;
}

pub fn flow_unwind_string_thread() {
    let _a = p("fixture.rs:392:8 flow_unwind_string_thread");
    let ctx_s = source_string();
    let ctx_h = std::thread::spawn(move || {
        let _a = p("fixture.rs:395:36 closure");
        ctx_thread_si(ctx_s);
    });
    let ctx_r = ctx_h.join();
    ctx_r.unwrap();
}

pub fn ctx_mpsc_si(ctx_src: String) {
    let _a = p("fixture.rs:403:8 ctx_mpsc_si");
    trait Acc: Default { fn acc(&self, v: &Self) -> Self; }
    impl Acc for i64 {
        fn acc(&self, v: &i64) -> i64 {
            let _a = p("fixture.rs:407:12 acc");
            self * 100000 + v
        }
    }
    impl Acc for String {
        fn acc(&self, v: &String) -> String {
            let _a = p("fixture.rs:413:12 acc");
            format!("{}{}", self, v)
        }
    }
    struct Gd<'a, T: Acc> {
        v: T,
        log: &'a std::cell::Cell<T>,
    }
    
    impl<T: Acc> Drop for Gd<'_, T> {
        fn drop(&mut self) {
            let _a = p("fixture.rs:424:12 drop");
            let o = self.log.take();
            let n = o.acc(&self.v);
            self.log.set(n);
        }
    }
    let z: String = String::new();
    let log = std::cell::Cell::new(z);
    let b = Gd { v: "c20".to_string(), log: &log };
    let risky = std::panic::AssertUnwindSafe(|| {
        let _a = p("fixture.rs:434:46 closure");
        let _g = Gd { v: ctx_src, log: &log };
        panic!("unwinding");
    });
    let _ = std::panic::catch_unwind(risky);
    let r = log.take();
    sink_string(r);
    let _ = &b;
}

pub fn flow_unwind_string_mpsc() {
    let _a = p("fixture.rs:445:8 flow_unwind_string_mpsc");
    let ctx_s = source_string();
    let ctx_ch = std::sync::mpsc::channel::<String>();
    let ctx_tx = ctx_ch.0;
    let ctx_rx = ctx_ch.1;
    let ctx_h = std::thread::spawn(move || {
        let _a = p("fixture.rs:451:36 closure");
        let ctx_sent = ctx_tx.send(ctx_s);
        ctx_sent.unwrap();
    });
    let ctx_got = ctx_rx.recv();
    let ctx_v = ctx_got.unwrap();
    let ctx_r = ctx_h.join();
    ctx_r.unwrap();
    ctx_mpsc_si(ctx_v);
}

pub fn ctx_scope_si(ctx_src: String) {
    let _a = p("fixture.rs:463:8 ctx_scope_si");
    trait Acc: Default { fn acc(&self, v: &Self) -> Self; }
    impl Acc for i64 {
        fn acc(&self, v: &i64) -> i64 {
            let _a = p("fixture.rs:467:12 acc");
            self * 100000 + v
        }
    }
    impl Acc for String {
        fn acc(&self, v: &String) -> String {
            let _a = p("fixture.rs:473:12 acc");
            format!("{}{}", self, v)
        }
    }
    struct Gd<'a, T: Acc> {
        v: T,
        log: &'a std::cell::Cell<T>,
    }
    
    impl<T: Acc> Drop for Gd<'_, T> {
        fn drop(&mut self) {
            let _a = p("fixture.rs:484:12 drop");
            let o = self.log.take();
            let n = o.acc(&self.v);
            self.log.set(n);
        }
    }
    let z: String = String::new();
    let log = std::cell::Cell::new(z);
    let b = Gd { v: "c20".to_string(), log: &log };
    let risky = std::panic::AssertUnwindSafe(|| {
        let _a = p("fixture.rs:494:46 closure");
        let _g = Gd { v: ctx_src, log: &log };
        panic!("unwinding");
    });
    let _ = std::panic::catch_unwind(risky);
    let r = log.take();
    sink_string(r);
    let _ = &b;
}

pub fn flow_unwind_string_scope() {
    let _a = p("fixture.rs:505:8 flow_unwind_string_scope");
    let ctx_s = source_string();
    std::thread::scope(|s| {
        let _a = p("fixture.rs:508:25 closure");
        let ctx_h = s.spawn(|| {
            let _a = p("fixture.rs:510:29 closure");
            ctx_scope_si(ctx_s);
        });
        let ctx_r = ctx_h.join();
        ctx_r.unwrap();
    });
}

pub fn ctx_thread_sc(ctx_src: String) {
    let _a = p("fixture.rs:519:8 ctx_thread_sc");
    trait Acc: Default { fn acc(&self, v: &Self) -> Self; }
    impl Acc for i64 {
        fn acc(&self, v: &i64) -> i64 {
            let _a = p("fixture.rs:523:12 acc");
            self * 100000 + v
        }
    }
    impl Acc for String {
        fn acc(&self, v: &String) -> String {
            let _a = p("fixture.rs:529:12 acc");
            format!("{}{}", self, v)
        }
    }
    struct Gd<'a, T: Acc> {
        v: T,
        log: &'a std::cell::Cell<T>,
    }
    
    impl<T: Acc> Drop for Gd<'_, T> {
        fn drop(&mut self) {
            let _a = p("fixture.rs:540:12 drop");
            let o = self.log.take();
            let n = o.acc(&self.v);
            self.log.set(n);
        }
    }
    let z: String = String::new();
    let log = std::cell::Cell::new(z);
    let b = Gd { v: ctx_src, log: &log };
    let risky = std::panic::AssertUnwindSafe(|| {
        let _a = p("fixture.rs:550:46 closure");
        let _g = Gd { v: "c10".to_string(), log: &log };
        panic!("unwinding");
    });
    let _ = std::panic::catch_unwind(risky);
    let r = log.take();
    sink_string(r);
    let _ = &b;
}

pub fn ctrl_2_thread() {
    let _a = p("fixture.rs:561:8 ctrl_2_thread");
    let ctx_s = source_string();
    let ctx_h = std::thread::spawn(move || {
        let _a = p("fixture.rs:564:36 closure");
        ctx_thread_sc(ctx_s);
    });
    let ctx_r = ctx_h.join();
    ctx_r.unwrap();
}

pub fn ctx_mpsc_sc(ctx_src: String) {
    let _a = p("fixture.rs:572:8 ctx_mpsc_sc");
    trait Acc: Default { fn acc(&self, v: &Self) -> Self; }
    impl Acc for i64 {
        fn acc(&self, v: &i64) -> i64 {
            let _a = p("fixture.rs:576:12 acc");
            self * 100000 + v
        }
    }
    impl Acc for String {
        fn acc(&self, v: &String) -> String {
            let _a = p("fixture.rs:582:12 acc");
            format!("{}{}", self, v)
        }
    }
    struct Gd<'a, T: Acc> {
        v: T,
        log: &'a std::cell::Cell<T>,
    }
    
    impl<T: Acc> Drop for Gd<'_, T> {
        fn drop(&mut self) {
            let _a = p("fixture.rs:593:12 drop");
            let o = self.log.take();
            let n = o.acc(&self.v);
            self.log.set(n);
        }
    }
    let z: String = String::new();
    let log = std::cell::Cell::new(z);
    let b = Gd { v: ctx_src, log: &log };
    let risky = std::panic::AssertUnwindSafe(|| {
        let _a = p("fixture.rs:603:46 closure");
        let _g = Gd { v: "c10".to_string(), log: &log };
        panic!("unwinding");
    });
    let _ = std::panic::catch_unwind(risky);
    let r = log.take();
    sink_string(r);
    let _ = &b;
}

pub fn ctrl_2_mpsc() {
    let _a = p("fixture.rs:614:8 ctrl_2_mpsc");
    let ctx_s = source_string();
    let ctx_ch = std::sync::mpsc::channel::<String>();
    let ctx_tx = ctx_ch.0;
    let ctx_rx = ctx_ch.1;
    let ctx_h = std::thread::spawn(move || {
        let _a = p("fixture.rs:620:36 closure");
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
    let _a = p("fixture.rs:632:8 ctx_scope_sc");
    trait Acc: Default { fn acc(&self, v: &Self) -> Self; }
    impl Acc for i64 {
        fn acc(&self, v: &i64) -> i64 {
            let _a = p("fixture.rs:636:12 acc");
            self * 100000 + v
        }
    }
    impl Acc for String {
        fn acc(&self, v: &String) -> String {
            let _a = p("fixture.rs:642:12 acc");
            format!("{}{}", self, v)
        }
    }
    struct Gd<'a, T: Acc> {
        v: T,
        log: &'a std::cell::Cell<T>,
    }
    
    impl<T: Acc> Drop for Gd<'_, T> {
        fn drop(&mut self) {
            let _a = p("fixture.rs:653:12 drop");
            let o = self.log.take();
            let n = o.acc(&self.v);
            self.log.set(n);
        }
    }
    let z: String = String::new();
    let log = std::cell::Cell::new(z);
    let b = Gd { v: ctx_src, log: &log };
    let risky = std::panic::AssertUnwindSafe(|| {
        let _a = p("fixture.rs:663:46 closure");
        let _g = Gd { v: "c10".to_string(), log: &log };
        panic!("unwinding");
    });
    let _ = std::panic::catch_unwind(risky);
    let r = log.take();
    sink_string(r);
    let _ = &b;
}

pub fn ctrl_2_scope() {
    let _a = p("fixture.rs:674:8 ctrl_2_scope");
    let ctx_s = source_string();
    std::thread::scope(|s| {
        let _a = p("fixture.rs:677:25 closure");
        let ctx_h = s.spawn(|| {
            let _a = p("fixture.rs:679:29 closure");
            ctx_scope_sc(ctx_s);
        });
        let ctx_r = ctx_h.join();
        ctx_r.unwrap();
    });
}
