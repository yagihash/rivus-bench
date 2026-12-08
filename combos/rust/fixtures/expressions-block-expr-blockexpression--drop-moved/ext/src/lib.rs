#![allow(dead_code, unused_imports, unused_variables)]

pub use rivus_bench_rt::rt; // a body that says `crate::rt::..` finds it here, as in the fixture's crate
use rivus_bench_rt::rt::{p, sink, sink_string};

pub fn ctx_pkg_i(ctx_src: i64) {
    let _a = p("ext/src/lib.rs:6:8 ctx_pkg_i");
    trait Acc: Default { fn acc(&self, v: &Self) -> Self; }
    impl Acc for i64 {
        fn acc(&self, v: &i64) -> i64 {
            let _a = p("ext/src/lib.rs:10:12 acc");
            self * 100000 + v
        }
    }
    impl Acc for String {
        fn acc(&self, v: &String) -> String {
            let _a = p("ext/src/lib.rs:16:12 acc");
            format!("{}{}", self, v)
        }
    }
    struct Gd<'a, T: Acc> {
        v: T,
        log: &'a std::cell::Cell<T>,
    }
    
    impl<T: Acc> Drop for Gd<'_, T> {
        fn drop(&mut self) {
            let _a = p("ext/src/lib.rs:27:12 drop");
            let o = self.log.take();
            let n = o.acc(&self.v);
            self.log.set(n);
        }
    }
    
    fn fl_consume<T: Acc>(_v: Gd<'_, T>) {
        let _a = p("ext/src/lib.rs:35:8 fl_consume");
    }
    let z: i64 = 0;
    let log = std::cell::Cell::new(z);
    let a = Gd { v: ctx_src, log: &log };
    let b = Gd { v: 20, log: &log };
    let c = Gd { v: 30, log: &log };
    fl_consume(a);
    std::mem::drop(b);
    let r = log.take();
    sink(r);
    let _ = &c;
}

pub fn ctx_pkg_c(ctx_src: i64) {
    let _a = p("ext/src/lib.rs:50:8 ctx_pkg_c");
    trait Acc: Default { fn acc(&self, v: &Self) -> Self; }
    impl Acc for i64 {
        fn acc(&self, v: &i64) -> i64 {
            let _a = p("ext/src/lib.rs:54:12 acc");
            self * 100000 + v
        }
    }
    impl Acc for String {
        fn acc(&self, v: &String) -> String {
            let _a = p("ext/src/lib.rs:60:12 acc");
            format!("{}{}", self, v)
        }
    }
    struct Gd<'a, T: Acc> {
        v: T,
        log: &'a std::cell::Cell<T>,
    }
    
    impl<T: Acc> Drop for Gd<'_, T> {
        fn drop(&mut self) {
            let _a = p("ext/src/lib.rs:71:12 drop");
            let o = self.log.take();
            let n = o.acc(&self.v);
            self.log.set(n);
        }
    }
    
    fn fl_consume<T: Acc>(_v: Gd<'_, T>) {
        let _a = p("ext/src/lib.rs:79:8 fl_consume");
    }
    let z: i64 = 0;
    let log = std::cell::Cell::new(z);
    let a = Gd { v: 10, log: &log };
    let b = Gd { v: 20, log: &log };
    let c = Gd { v: ctx_src, log: &log };
    fl_consume(a);
    std::mem::drop(b);
    let r = log.take();
    sink(r);
    let _ = &c;
}

pub fn ctx_pkg_si(ctx_src: String) {
    let _a = p("ext/src/lib.rs:94:8 ctx_pkg_si");
    trait Acc: Default { fn acc(&self, v: &Self) -> Self; }
    impl Acc for i64 {
        fn acc(&self, v: &i64) -> i64 {
            let _a = p("ext/src/lib.rs:98:12 acc");
            self * 100000 + v
        }
    }
    impl Acc for String {
        fn acc(&self, v: &String) -> String {
            let _a = p("ext/src/lib.rs:104:12 acc");
            format!("{}{}", self, v)
        }
    }
    struct Gd<'a, T: Acc> {
        v: T,
        log: &'a std::cell::Cell<T>,
    }
    
    impl<T: Acc> Drop for Gd<'_, T> {
        fn drop(&mut self) {
            let _a = p("ext/src/lib.rs:115:12 drop");
            let o = self.log.take();
            let n = o.acc(&self.v);
            self.log.set(n);
        }
    }
    
    fn fl_consume<T: Acc>(_v: Gd<'_, T>) {
        let _a = p("ext/src/lib.rs:123:8 fl_consume");
    }
    let z: String = String::new();
    let log = std::cell::Cell::new(z);
    let a = Gd { v: ctx_src, log: &log };
    let b = Gd { v: "c20".to_string(), log: &log };
    let c = Gd { v: "c30".to_string(), log: &log };
    fl_consume(a);
    std::mem::drop(b);
    let r = log.take();
    sink_string(r);
    let _ = &c;
}

pub fn ctx_pkg_sc(ctx_src: String) {
    let _a = p("ext/src/lib.rs:138:8 ctx_pkg_sc");
    trait Acc: Default { fn acc(&self, v: &Self) -> Self; }
    impl Acc for i64 {
        fn acc(&self, v: &i64) -> i64 {
            let _a = p("ext/src/lib.rs:142:12 acc");
            self * 100000 + v
        }
    }
    impl Acc for String {
        fn acc(&self, v: &String) -> String {
            let _a = p("ext/src/lib.rs:148:12 acc");
            format!("{}{}", self, v)
        }
    }
    struct Gd<'a, T: Acc> {
        v: T,
        log: &'a std::cell::Cell<T>,
    }
    
    impl<T: Acc> Drop for Gd<'_, T> {
        fn drop(&mut self) {
            let _a = p("ext/src/lib.rs:159:12 drop");
            let o = self.log.take();
            let n = o.acc(&self.v);
            self.log.set(n);
        }
    }
    
    fn fl_consume<T: Acc>(_v: Gd<'_, T>) {
        let _a = p("ext/src/lib.rs:167:8 fl_consume");
    }
    let z: String = String::new();
    let log = std::cell::Cell::new(z);
    let a = Gd { v: "c10".to_string(), log: &log };
    let b = Gd { v: "c20".to_string(), log: &log };
    let c = Gd { v: ctx_src, log: &log };
    fl_consume(a);
    std::mem::drop(b);
    let r = log.take();
    sink_string(r);
    let _ = &c;
}
