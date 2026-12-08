#![allow(dead_code, unused_imports, unused_variables)]

pub use rivus_bench_rt::rt; // a body that says `crate::rt::..` finds it here, as in the fixture's crate
use rivus_bench_rt::rt::{p};

pub fn ctx_pkg_i(ctx_src: i64) -> i64 {
    let _a = p("ext/src/lib.rs:6:8 ctx_pkg_i");
    #[allow(unused_assignments)] let mut ctx_res: i64 = 0;
    trait Acc: Default { fn acc(&self, v: &Self) -> Self; }
    impl Acc for i64 {
        fn acc(&self, v: &i64) -> i64 {
            let _a = p("ext/src/lib.rs:11:12 acc");
            self * 100000 + v
        }
    }
    impl Acc for String {
        fn acc(&self, v: &String) -> String {
            let _a = p("ext/src/lib.rs:17:12 acc");
            format!("{}{}", self, v)
        }
    }
    struct Gd<'a, T: Acc> {
        v: T,
        log: &'a std::cell::Cell<T>,
    }
    
    impl<T: Acc> Drop for Gd<'_, T> {
        fn drop(&mut self) {
            let _a = p("ext/src/lib.rs:28:12 drop");
            let o = self.log.take();
            let n = o.acc(&self.v);
            self.log.set(n);
        }
    }
    let z: i64 = 0;
    let log = std::cell::Cell::new(z);
    let b = Gd { v: 20, log: &log };
    let risky = std::panic::AssertUnwindSafe(|| {
        let _a = p("ext/src/lib.rs:38:46 closure");
        let _g = Gd { v: ctx_src, log: &log };
        panic!("unwinding");
    });
    let _ = std::panic::catch_unwind(risky);
    let r = log.take();
    ctx_res = r;
    let _ = &b;
    ctx_res
}

pub fn ctx_pkg_c(ctx_src: i64) -> i64 {
    let _a = p("ext/src/lib.rs:50:8 ctx_pkg_c");
    #[allow(unused_assignments)] let mut ctx_res: i64 = 0;
    trait Acc: Default { fn acc(&self, v: &Self) -> Self; }
    impl Acc for i64 {
        fn acc(&self, v: &i64) -> i64 {
            let _a = p("ext/src/lib.rs:55:12 acc");
            self * 100000 + v
        }
    }
    impl Acc for String {
        fn acc(&self, v: &String) -> String {
            let _a = p("ext/src/lib.rs:61:12 acc");
            format!("{}{}", self, v)
        }
    }
    struct Gd<'a, T: Acc> {
        v: T,
        log: &'a std::cell::Cell<T>,
    }
    
    impl<T: Acc> Drop for Gd<'_, T> {
        fn drop(&mut self) {
            let _a = p("ext/src/lib.rs:72:12 drop");
            let o = self.log.take();
            let n = o.acc(&self.v);
            self.log.set(n);
        }
    }
    let z: i64 = 0;
    let log = std::cell::Cell::new(z);
    let b = Gd { v: ctx_src, log: &log };
    let risky = std::panic::AssertUnwindSafe(|| {
        let _a = p("ext/src/lib.rs:82:46 closure");
        let _g = Gd { v: 10, log: &log };
        panic!("unwinding");
    });
    let _ = std::panic::catch_unwind(risky);
    let r = log.take();
    ctx_res = r;
    let _ = &b;
    ctx_res
}
