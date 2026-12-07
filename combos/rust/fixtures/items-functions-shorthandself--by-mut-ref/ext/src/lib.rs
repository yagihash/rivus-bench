#![allow(dead_code, unused_imports, unused_variables)]

pub use rivus_bench_rt::rt; // a body that says `crate::rt::..` finds it here, as in the fixture's crate
use rivus_bench_rt::rt::{p, sink};

pub fn ctx_pkg_e(ctx_src: i64) {
    let _a = p("ext/src/lib.rs:6:8 ctx_pkg_e");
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
    
    struct FlCell<T> { v: T }
    
    impl<T: Acc> FlCell<T> {
        fn fl_add(&mut self, n: T) {
            let _a = p("ext/src/lib.rs:25:12 FlCell::fl_add");
            let o = std::mem::take(&mut self.v);
            self.v = o.acc(&n);
        }
    }
    let mut c = FlCell { v: ctx_src };
    let n: i64 = 20;
    let u: i64 = 30;
    c.fl_add(n);
    sink(c.v.clone());
}

pub fn ctx_pkg_c(ctx_src: i64) {
    let _a = p("ext/src/lib.rs:38:8 ctx_pkg_c");
    trait Acc: Default { fn acc(&self, v: &Self) -> Self; }
    impl Acc for i64 {
        fn acc(&self, v: &i64) -> i64 {
            let _a = p("ext/src/lib.rs:42:12 acc");
            self * 100000 + v
        }
    }
    impl Acc for String {
        fn acc(&self, v: &String) -> String {
            let _a = p("ext/src/lib.rs:48:12 acc");
            format!("{}{}", self, v)
        }
    }
    
    struct FlCell<T> { v: T }
    
    impl<T: Acc> FlCell<T> {
        fn fl_add(&mut self, n: T) {
            let _a = p("ext/src/lib.rs:57:12 FlCell::fl_add");
            let o = std::mem::take(&mut self.v);
            self.v = o.acc(&n);
        }
    }
    let mut c = FlCell { v: 10 };
    let n: i64 = 20;
    let u: i64 = ctx_src;
    c.fl_add(n);
    sink(c.v.clone());
}
