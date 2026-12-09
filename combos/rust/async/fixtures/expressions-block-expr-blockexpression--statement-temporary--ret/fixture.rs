use crate::rt::{p, t};

pub fn fixture() {
    let _a = p("fixture.rs:3:8 fixture");
    t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{sink, source};

pub fn ctx_thread_i(ctx_src: i64) -> i64 {
    let _a = p("fixture.rs:12:8 ctx_thread_i");
    #[allow(unused_assignments)] let mut ctx_res: i64 = 0;
    trait Acc: Default { fn acc(&self, v: &Self) -> Self; }
    impl Acc for i64 {
        fn acc(&self, v: &i64) -> i64 {
            let _a = p("fixture.rs:17:12 acc");
            self * 100000 + v
        }
    }
    impl Acc for String {
        fn acc(&self, v: &String) -> String {
            let _a = p("fixture.rs:23:12 acc");
            format!("{}{}", self, v)
        }
    }
    struct Gd<'a, T: Acc> {
        v: T,
        log: &'a std::cell::Cell<T>,
    }
    
    impl<T: Acc> Drop for Gd<'_, T> {
        fn drop(&mut self) {
            let _a = p("fixture.rs:34:12 drop");
            let o = self.log.take();
            let n = o.acc(&self.v);
            self.log.set(n);
        }
    }
    let z: i64 = 0;
    let log = std::cell::Cell::new(z);
    let a: i64 = ctx_src;
    let _n = (Gd { v: a, log: &log }).v.clone();
    let b = Gd { v: 20, log: &log };
    let r = log.take();
    ctx_res = r;
    let _ = &b;
    ctx_res
}

pub fn flow_statement_end_thread() {
    let _a = p("fixture.rs:52:8 flow_statement_end_thread");
    let ctx_s = source();
    let ctx_h = std::thread::spawn(move || -> i64 {
        let _a = p("fixture.rs:55:36 closure");
        ctx_thread_i(ctx_s)
    });
    let ctx_j = ctx_h.join();
    let ctx_r = ctx_j.unwrap();
    sink(ctx_r);
}

pub fn ctx_mpsc_i(ctx_src: i64) -> i64 {
    let _a = p("fixture.rs:64:8 ctx_mpsc_i");
    #[allow(unused_assignments)] let mut ctx_res: i64 = 0;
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
    let a: i64 = ctx_src;
    let _n = (Gd { v: a, log: &log }).v.clone();
    let b = Gd { v: 20, log: &log };
    let r = log.take();
    ctx_res = r;
    let _ = &b;
    ctx_res
}

pub fn flow_statement_end_mpsc() {
    let _a = p("fixture.rs:104:8 flow_statement_end_mpsc");
    let ctx_s = source();
    let ctx_ch = std::sync::mpsc::channel::<i64>();
    let ctx_tx = ctx_ch.0;
    let ctx_rx = ctx_ch.1;
    let ctx_h = std::thread::spawn(move || {
        let _a = p("fixture.rs:110:36 closure");
        let ctx_v = ctx_mpsc_i(ctx_s);
        let ctx_sent = ctx_tx.send(ctx_v);
        ctx_sent.unwrap();
    });
    let ctx_got = ctx_rx.recv();
    let ctx_r = ctx_got.unwrap();
    let ctx_j = ctx_h.join();
    ctx_j.unwrap();
    sink(ctx_r);
}

pub fn ctx_scope_i(ctx_src: i64) -> i64 {
    let _a = p("fixture.rs:123:8 ctx_scope_i");
    #[allow(unused_assignments)] let mut ctx_res: i64 = 0;
    trait Acc: Default { fn acc(&self, v: &Self) -> Self; }
    impl Acc for i64 {
        fn acc(&self, v: &i64) -> i64 {
            let _a = p("fixture.rs:128:12 acc");
            self * 100000 + v
        }
    }
    impl Acc for String {
        fn acc(&self, v: &String) -> String {
            let _a = p("fixture.rs:134:12 acc");
            format!("{}{}", self, v)
        }
    }
    struct Gd<'a, T: Acc> {
        v: T,
        log: &'a std::cell::Cell<T>,
    }
    
    impl<T: Acc> Drop for Gd<'_, T> {
        fn drop(&mut self) {
            let _a = p("fixture.rs:145:12 drop");
            let o = self.log.take();
            let n = o.acc(&self.v);
            self.log.set(n);
        }
    }
    let z: i64 = 0;
    let log = std::cell::Cell::new(z);
    let a: i64 = ctx_src;
    let _n = (Gd { v: a, log: &log }).v.clone();
    let b = Gd { v: 20, log: &log };
    let r = log.take();
    ctx_res = r;
    let _ = &b;
    ctx_res
}

pub fn flow_statement_end_scope() {
    let _a = p("fixture.rs:163:8 flow_statement_end_scope");
    let ctx_s = source();
    let ctx_r = std::thread::scope(|s| -> i64 {
        let _a = p("fixture.rs:166:37 closure");
        let ctx_h = s.spawn(|| -> i64 {
            let _a = p("fixture.rs:168:29 closure");
            ctx_scope_i(ctx_s)
        });
        let ctx_j = ctx_h.join();
        ctx_j.unwrap()
    });
    sink(ctx_r);
}

pub fn ctx_thread_c(ctx_src: i64) -> i64 {
    let _a = p("fixture.rs:178:8 ctx_thread_c");
    #[allow(unused_assignments)] let mut ctx_res: i64 = 0;
    trait Acc: Default { fn acc(&self, v: &Self) -> Self; }
    impl Acc for i64 {
        fn acc(&self, v: &i64) -> i64 {
            let _a = p("fixture.rs:183:12 acc");
            self * 100000 + v
        }
    }
    impl Acc for String {
        fn acc(&self, v: &String) -> String {
            let _a = p("fixture.rs:189:12 acc");
            format!("{}{}", self, v)
        }
    }
    struct Gd<'a, T: Acc> {
        v: T,
        log: &'a std::cell::Cell<T>,
    }
    
    impl<T: Acc> Drop for Gd<'_, T> {
        fn drop(&mut self) {
            let _a = p("fixture.rs:200:12 drop");
            let o = self.log.take();
            let n = o.acc(&self.v);
            self.log.set(n);
        }
    }
    let z: i64 = 0;
    let log = std::cell::Cell::new(z);
    let a: i64 = 10;
    let _n = (Gd { v: a, log: &log }).v.clone();
    let b = Gd { v: ctx_src, log: &log };
    let r = log.take();
    ctx_res = r;
    let _ = &b;
    ctx_res
}

pub fn ctrl_1_thread() {
    let _a = p("fixture.rs:218:8 ctrl_1_thread");
    let ctx_s = source();
    let ctx_h = std::thread::spawn(move || -> i64 {
        let _a = p("fixture.rs:221:36 closure");
        ctx_thread_c(ctx_s)
    });
    let ctx_j = ctx_h.join();
    let ctx_r = ctx_j.unwrap();
    sink(ctx_r);
}

pub fn ctx_mpsc_c(ctx_src: i64) -> i64 {
    let _a = p("fixture.rs:230:8 ctx_mpsc_c");
    #[allow(unused_assignments)] let mut ctx_res: i64 = 0;
    trait Acc: Default { fn acc(&self, v: &Self) -> Self; }
    impl Acc for i64 {
        fn acc(&self, v: &i64) -> i64 {
            let _a = p("fixture.rs:235:12 acc");
            self * 100000 + v
        }
    }
    impl Acc for String {
        fn acc(&self, v: &String) -> String {
            let _a = p("fixture.rs:241:12 acc");
            format!("{}{}", self, v)
        }
    }
    struct Gd<'a, T: Acc> {
        v: T,
        log: &'a std::cell::Cell<T>,
    }
    
    impl<T: Acc> Drop for Gd<'_, T> {
        fn drop(&mut self) {
            let _a = p("fixture.rs:252:12 drop");
            let o = self.log.take();
            let n = o.acc(&self.v);
            self.log.set(n);
        }
    }
    let z: i64 = 0;
    let log = std::cell::Cell::new(z);
    let a: i64 = 10;
    let _n = (Gd { v: a, log: &log }).v.clone();
    let b = Gd { v: ctx_src, log: &log };
    let r = log.take();
    ctx_res = r;
    let _ = &b;
    ctx_res
}

pub fn ctrl_1_mpsc() {
    let _a = p("fixture.rs:270:8 ctrl_1_mpsc");
    let ctx_s = source();
    let ctx_ch = std::sync::mpsc::channel::<i64>();
    let ctx_tx = ctx_ch.0;
    let ctx_rx = ctx_ch.1;
    let ctx_h = std::thread::spawn(move || {
        let _a = p("fixture.rs:276:36 closure");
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
    let _a = p("fixture.rs:289:8 ctx_scope_c");
    #[allow(unused_assignments)] let mut ctx_res: i64 = 0;
    trait Acc: Default { fn acc(&self, v: &Self) -> Self; }
    impl Acc for i64 {
        fn acc(&self, v: &i64) -> i64 {
            let _a = p("fixture.rs:294:12 acc");
            self * 100000 + v
        }
    }
    impl Acc for String {
        fn acc(&self, v: &String) -> String {
            let _a = p("fixture.rs:300:12 acc");
            format!("{}{}", self, v)
        }
    }
    struct Gd<'a, T: Acc> {
        v: T,
        log: &'a std::cell::Cell<T>,
    }
    
    impl<T: Acc> Drop for Gd<'_, T> {
        fn drop(&mut self) {
            let _a = p("fixture.rs:311:12 drop");
            let o = self.log.take();
            let n = o.acc(&self.v);
            self.log.set(n);
        }
    }
    let z: i64 = 0;
    let log = std::cell::Cell::new(z);
    let a: i64 = 10;
    let _n = (Gd { v: a, log: &log }).v.clone();
    let b = Gd { v: ctx_src, log: &log };
    let r = log.take();
    ctx_res = r;
    let _ = &b;
    ctx_res
}

pub fn ctrl_1_scope() {
    let _a = p("fixture.rs:329:8 ctrl_1_scope");
    let ctx_s = source();
    let ctx_r = std::thread::scope(|s| -> i64 {
        let _a = p("fixture.rs:332:37 closure");
        let ctx_h = s.spawn(|| -> i64 {
            let _a = p("fixture.rs:334:29 closure");
            ctx_scope_c(ctx_s)
        });
        let ctx_j = ctx_h.join();
        ctx_j.unwrap()
    });
    sink(ctx_r);
}
