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
    let _k = 30;
    let z: i64 = 0;
    let log = std::cell::Cell::new(z);
    {
        let _x = Gd { v: ctx_src, log: &log };
        let _y = Gd { v: 20, log: &log };
    }
    let r = log.take();
    sink(r);
}

pub fn ctx_pkg_c(ctx_src: i64) {
    let _a = p("ext/src/lib.rs:45:8 ctx_pkg_c");
    trait Acc: Default { fn acc(&self, v: &Self) -> Self; }
    impl Acc for i64 {
        fn acc(&self, v: &i64) -> i64 {
            let _a = p("ext/src/lib.rs:49:12 acc");
            self * 100000 + v
        }
    }
    impl Acc for String {
        fn acc(&self, v: &String) -> String {
            let _a = p("ext/src/lib.rs:55:12 acc");
            format!("{}{}", self, v)
        }
    }
    struct Gd<'a, T: Acc> {
        v: T,
        log: &'a std::cell::Cell<T>,
    }
    
    impl<T: Acc> Drop for Gd<'_, T> {
        fn drop(&mut self) {
            let _a = p("ext/src/lib.rs:66:12 drop");
            let o = self.log.take();
            let n = o.acc(&self.v);
            self.log.set(n);
        }
    }
    let _k = ctx_src;
    let z: i64 = 0;
    let log = std::cell::Cell::new(z);
    {
        let _x = Gd { v: 10, log: &log };
        let _y = Gd { v: 20, log: &log };
    }
    let r = log.take();
    sink(r);
}

pub fn ctx_pkg_si(ctx_src: String) {
    let _a = p("ext/src/lib.rs:84:8 ctx_pkg_si");
    trait Acc: Default { fn acc(&self, v: &Self) -> Self; }
    impl Acc for i64 {
        fn acc(&self, v: &i64) -> i64 {
            let _a = p("ext/src/lib.rs:88:12 acc");
            self * 100000 + v
        }
    }
    impl Acc for String {
        fn acc(&self, v: &String) -> String {
            let _a = p("ext/src/lib.rs:94:12 acc");
            format!("{}{}", self, v)
        }
    }
    struct Gd<'a, T: Acc> {
        v: T,
        log: &'a std::cell::Cell<T>,
    }
    
    impl<T: Acc> Drop for Gd<'_, T> {
        fn drop(&mut self) {
            let _a = p("ext/src/lib.rs:105:12 drop");
            let o = self.log.take();
            let n = o.acc(&self.v);
            self.log.set(n);
        }
    }
    let _k = "c30".to_string();
    let z: String = String::new();
    let log = std::cell::Cell::new(z);
    {
        let _x = Gd { v: ctx_src, log: &log };
        let _y = Gd { v: "c20".to_string(), log: &log };
    }
    let r = log.take();
    sink_string(r);
}

pub fn ctx_pkg_sc(ctx_src: String) {
    let _a = p("ext/src/lib.rs:123:8 ctx_pkg_sc");
    trait Acc: Default { fn acc(&self, v: &Self) -> Self; }
    impl Acc for i64 {
        fn acc(&self, v: &i64) -> i64 {
            let _a = p("ext/src/lib.rs:127:12 acc");
            self * 100000 + v
        }
    }
    impl Acc for String {
        fn acc(&self, v: &String) -> String {
            let _a = p("ext/src/lib.rs:133:12 acc");
            format!("{}{}", self, v)
        }
    }
    struct Gd<'a, T: Acc> {
        v: T,
        log: &'a std::cell::Cell<T>,
    }
    
    impl<T: Acc> Drop for Gd<'_, T> {
        fn drop(&mut self) {
            let _a = p("ext/src/lib.rs:144:12 drop");
            let o = self.log.take();
            let n = o.acc(&self.v);
            self.log.set(n);
        }
    }
    let _k = ctx_src;
    let z: String = String::new();
    let log = std::cell::Cell::new(z);
    {
        let _x = Gd { v: "c10".to_string(), log: &log };
        let _y = Gd { v: "c20".to_string(), log: &log };
    }
    let r = log.take();
    sink_string(r);
}
