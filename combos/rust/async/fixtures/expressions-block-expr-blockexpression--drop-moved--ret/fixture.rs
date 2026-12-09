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
    
    fn fl_consume<T: Acc>(_v: Gd<'_, T>) {
        let _a = p("fixture.rs:42:8 fl_consume");
    }
    let z: i64 = 0;
    let log = std::cell::Cell::new(z);
    let a = Gd { v: ctx_src, log: &log };
    let b = Gd { v: 20, log: &log };
    let c = Gd { v: 30, log: &log };
    fl_consume(a);
    std::mem::drop(b);
    let r = log.take();
    ctx_res = r;
    let _ = &c;
    ctx_res
}

pub fn flow_moved_into_call_thread() {
    let _a = p("fixture.rs:58:8 flow_moved_into_call_thread");
    let ctx_s = source();
    let ctx_h = std::thread::spawn(move || -> i64 {
        let _a = p("fixture.rs:61:36 closure");
        ctx_thread_i(ctx_s)
    });
    let ctx_j = ctx_h.join();
    let ctx_r = ctx_j.unwrap();
    sink(ctx_r);
}

pub fn ctx_mpsc_i(ctx_src: i64) -> i64 {
    let _a = p("fixture.rs:70:8 ctx_mpsc_i");
    #[allow(unused_assignments)] let mut ctx_res: i64 = 0;
    trait Acc: Default { fn acc(&self, v: &Self) -> Self; }
    impl Acc for i64 {
        fn acc(&self, v: &i64) -> i64 {
            let _a = p("fixture.rs:75:12 acc");
            self * 100000 + v
        }
    }
    impl Acc for String {
        fn acc(&self, v: &String) -> String {
            let _a = p("fixture.rs:81:12 acc");
            format!("{}{}", self, v)
        }
    }
    struct Gd<'a, T: Acc> {
        v: T,
        log: &'a std::cell::Cell<T>,
    }
    
    impl<T: Acc> Drop for Gd<'_, T> {
        fn drop(&mut self) {
            let _a = p("fixture.rs:92:12 drop");
            let o = self.log.take();
            let n = o.acc(&self.v);
            self.log.set(n);
        }
    }
    
    fn fl_consume<T: Acc>(_v: Gd<'_, T>) {
        let _a = p("fixture.rs:100:8 fl_consume");
    }
    let z: i64 = 0;
    let log = std::cell::Cell::new(z);
    let a = Gd { v: ctx_src, log: &log };
    let b = Gd { v: 20, log: &log };
    let c = Gd { v: 30, log: &log };
    fl_consume(a);
    std::mem::drop(b);
    let r = log.take();
    ctx_res = r;
    let _ = &c;
    ctx_res
}

pub fn flow_moved_into_call_mpsc() {
    let _a = p("fixture.rs:116:8 flow_moved_into_call_mpsc");
    let ctx_s = source();
    let ctx_ch = std::sync::mpsc::channel::<i64>();
    let ctx_tx = ctx_ch.0;
    let ctx_rx = ctx_ch.1;
    let ctx_h = std::thread::spawn(move || {
        let _a = p("fixture.rs:122:36 closure");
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
    let _a = p("fixture.rs:135:8 ctx_scope_i");
    #[allow(unused_assignments)] let mut ctx_res: i64 = 0;
    trait Acc: Default { fn acc(&self, v: &Self) -> Self; }
    impl Acc for i64 {
        fn acc(&self, v: &i64) -> i64 {
            let _a = p("fixture.rs:140:12 acc");
            self * 100000 + v
        }
    }
    impl Acc for String {
        fn acc(&self, v: &String) -> String {
            let _a = p("fixture.rs:146:12 acc");
            format!("{}{}", self, v)
        }
    }
    struct Gd<'a, T: Acc> {
        v: T,
        log: &'a std::cell::Cell<T>,
    }
    
    impl<T: Acc> Drop for Gd<'_, T> {
        fn drop(&mut self) {
            let _a = p("fixture.rs:157:12 drop");
            let o = self.log.take();
            let n = o.acc(&self.v);
            self.log.set(n);
        }
    }
    
    fn fl_consume<T: Acc>(_v: Gd<'_, T>) {
        let _a = p("fixture.rs:165:8 fl_consume");
    }
    let z: i64 = 0;
    let log = std::cell::Cell::new(z);
    let a = Gd { v: ctx_src, log: &log };
    let b = Gd { v: 20, log: &log };
    let c = Gd { v: 30, log: &log };
    fl_consume(a);
    std::mem::drop(b);
    let r = log.take();
    ctx_res = r;
    let _ = &c;
    ctx_res
}

pub fn flow_moved_into_call_scope() {
    let _a = p("fixture.rs:181:8 flow_moved_into_call_scope");
    let ctx_s = source();
    let ctx_r = std::thread::scope(|s| -> i64 {
        let _a = p("fixture.rs:184:37 closure");
        let ctx_h = s.spawn(|| -> i64 {
            let _a = p("fixture.rs:186:29 closure");
            ctx_scope_i(ctx_s)
        });
        let ctx_j = ctx_h.join();
        ctx_j.unwrap()
    });
    sink(ctx_r);
}

pub fn ctx_thread_c(ctx_src: i64) -> i64 {
    let _a = p("fixture.rs:196:8 ctx_thread_c");
    #[allow(unused_assignments)] let mut ctx_res: i64 = 0;
    trait Acc: Default { fn acc(&self, v: &Self) -> Self; }
    impl Acc for i64 {
        fn acc(&self, v: &i64) -> i64 {
            let _a = p("fixture.rs:201:12 acc");
            self * 100000 + v
        }
    }
    impl Acc for String {
        fn acc(&self, v: &String) -> String {
            let _a = p("fixture.rs:207:12 acc");
            format!("{}{}", self, v)
        }
    }
    struct Gd<'a, T: Acc> {
        v: T,
        log: &'a std::cell::Cell<T>,
    }
    
    impl<T: Acc> Drop for Gd<'_, T> {
        fn drop(&mut self) {
            let _a = p("fixture.rs:218:12 drop");
            let o = self.log.take();
            let n = o.acc(&self.v);
            self.log.set(n);
        }
    }
    
    fn fl_consume<T: Acc>(_v: Gd<'_, T>) {
        let _a = p("fixture.rs:226:8 fl_consume");
    }
    let z: i64 = 0;
    let log = std::cell::Cell::new(z);
    let a = Gd { v: 10, log: &log };
    let b = Gd { v: 20, log: &log };
    let c = Gd { v: ctx_src, log: &log };
    fl_consume(a);
    std::mem::drop(b);
    let r = log.take();
    ctx_res = r;
    let _ = &c;
    ctx_res
}

pub fn ctrl_1_thread() {
    let _a = p("fixture.rs:242:8 ctrl_1_thread");
    let ctx_s = source();
    let ctx_h = std::thread::spawn(move || -> i64 {
        let _a = p("fixture.rs:245:36 closure");
        ctx_thread_c(ctx_s)
    });
    let ctx_j = ctx_h.join();
    let ctx_r = ctx_j.unwrap();
    sink(ctx_r);
}

pub fn ctx_mpsc_c(ctx_src: i64) -> i64 {
    let _a = p("fixture.rs:254:8 ctx_mpsc_c");
    #[allow(unused_assignments)] let mut ctx_res: i64 = 0;
    trait Acc: Default { fn acc(&self, v: &Self) -> Self; }
    impl Acc for i64 {
        fn acc(&self, v: &i64) -> i64 {
            let _a = p("fixture.rs:259:12 acc");
            self * 100000 + v
        }
    }
    impl Acc for String {
        fn acc(&self, v: &String) -> String {
            let _a = p("fixture.rs:265:12 acc");
            format!("{}{}", self, v)
        }
    }
    struct Gd<'a, T: Acc> {
        v: T,
        log: &'a std::cell::Cell<T>,
    }
    
    impl<T: Acc> Drop for Gd<'_, T> {
        fn drop(&mut self) {
            let _a = p("fixture.rs:276:12 drop");
            let o = self.log.take();
            let n = o.acc(&self.v);
            self.log.set(n);
        }
    }
    
    fn fl_consume<T: Acc>(_v: Gd<'_, T>) {
        let _a = p("fixture.rs:284:8 fl_consume");
    }
    let z: i64 = 0;
    let log = std::cell::Cell::new(z);
    let a = Gd { v: 10, log: &log };
    let b = Gd { v: 20, log: &log };
    let c = Gd { v: ctx_src, log: &log };
    fl_consume(a);
    std::mem::drop(b);
    let r = log.take();
    ctx_res = r;
    let _ = &c;
    ctx_res
}

pub fn ctrl_1_mpsc() {
    let _a = p("fixture.rs:300:8 ctrl_1_mpsc");
    let ctx_s = source();
    let ctx_ch = std::sync::mpsc::channel::<i64>();
    let ctx_tx = ctx_ch.0;
    let ctx_rx = ctx_ch.1;
    let ctx_h = std::thread::spawn(move || {
        let _a = p("fixture.rs:306:36 closure");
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
    let _a = p("fixture.rs:319:8 ctx_scope_c");
    #[allow(unused_assignments)] let mut ctx_res: i64 = 0;
    trait Acc: Default { fn acc(&self, v: &Self) -> Self; }
    impl Acc for i64 {
        fn acc(&self, v: &i64) -> i64 {
            let _a = p("fixture.rs:324:12 acc");
            self * 100000 + v
        }
    }
    impl Acc for String {
        fn acc(&self, v: &String) -> String {
            let _a = p("fixture.rs:330:12 acc");
            format!("{}{}", self, v)
        }
    }
    struct Gd<'a, T: Acc> {
        v: T,
        log: &'a std::cell::Cell<T>,
    }
    
    impl<T: Acc> Drop for Gd<'_, T> {
        fn drop(&mut self) {
            let _a = p("fixture.rs:341:12 drop");
            let o = self.log.take();
            let n = o.acc(&self.v);
            self.log.set(n);
        }
    }
    
    fn fl_consume<T: Acc>(_v: Gd<'_, T>) {
        let _a = p("fixture.rs:349:8 fl_consume");
    }
    let z: i64 = 0;
    let log = std::cell::Cell::new(z);
    let a = Gd { v: 10, log: &log };
    let b = Gd { v: 20, log: &log };
    let c = Gd { v: ctx_src, log: &log };
    fl_consume(a);
    std::mem::drop(b);
    let r = log.take();
    ctx_res = r;
    let _ = &c;
    ctx_res
}

pub fn ctrl_1_scope() {
    let _a = p("fixture.rs:365:8 ctrl_1_scope");
    let ctx_s = source();
    let ctx_r = std::thread::scope(|s| -> i64 {
        let _a = p("fixture.rs:368:37 closure");
        let ctx_h = s.spawn(|| -> i64 {
            let _a = p("fixture.rs:370:29 closure");
            ctx_scope_c(ctx_s)
        });
        let ctx_j = ctx_h.join();
        ctx_j.unwrap()
    });
    sink(ctx_r);
}
