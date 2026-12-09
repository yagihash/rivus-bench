#![allow(dead_code, unused_imports, unused_variables)]

pub use rivus_bench_rt::rt; // a body that says `crate::rt::..` finds it here, as in the fixture's crate
use rivus_bench_rt::rt::{p, sink, sink_string};

pub fn ctx_xmod_e(ctx_src: i64) {
    let _a = p("lib/src/lib.rs:6:8 ctx_xmod_e");
    trait Acc: Default { fn acc(&self, v: &Self) -> Self; }
    impl Acc for i64 {
        fn acc(&self, v: &i64) -> i64 {
            let _a = p("lib/src/lib.rs:10:12 acc");
            self * 100000 + v
        }
    }
    impl Acc for String {
        fn acc(&self, v: &String) -> String {
            let _a = p("lib/src/lib.rs:16:12 acc");
            format!("{}{}", self, v)
        }
    }
    struct FlCell<T> { v: T }
    impl<T: Acc> FlCell<T> {
        const K: i64 = 3;
        fn fl_new(v: T) -> FlCell<T> { FlCell { v } }
        fn fl_sum(&self) -> T {
            let _a = p("lib/src/lib.rs:25:12 FlCell::fl_sum");
            let _k = Self::K;
            self.v.acc(&self.v)
        }
    }
    let a: i64 = ctx_src;
    let c = FlCell::fl_new(a);
    let u: i64 = 20;
    let r = c.fl_sum();
    sink(r);
}

pub fn ctx_xmod_c(ctx_src: i64) {
    let _a = p("lib/src/lib.rs:38:8 ctx_xmod_c");
    trait Acc: Default { fn acc(&self, v: &Self) -> Self; }
    impl Acc for i64 {
        fn acc(&self, v: &i64) -> i64 {
            let _a = p("lib/src/lib.rs:42:12 acc");
            self * 100000 + v
        }
    }
    impl Acc for String {
        fn acc(&self, v: &String) -> String {
            let _a = p("lib/src/lib.rs:48:12 acc");
            format!("{}{}", self, v)
        }
    }
    struct FlCell<T> { v: T }
    impl<T: Acc> FlCell<T> {
        const K: i64 = 3;
        fn fl_new(v: T) -> FlCell<T> { FlCell { v } }
        fn fl_sum(&self) -> T {
            let _a = p("lib/src/lib.rs:57:12 FlCell::fl_sum");
            let _k = Self::K;
            self.v.acc(&self.v)
        }
    }
    let a: i64 = 10;
    let c = FlCell::fl_new(a);
    let u: i64 = ctx_src;
    let r = c.fl_sum();
    sink(r);
}

pub fn ctx_xmod_se(ctx_src: String) {
    let _a = p("lib/src/lib.rs:70:8 ctx_xmod_se");
    trait Acc: Default { fn acc(&self, v: &Self) -> Self; }
    impl Acc for i64 {
        fn acc(&self, v: &i64) -> i64 {
            let _a = p("lib/src/lib.rs:74:12 acc");
            self * 100000 + v
        }
    }
    impl Acc for String {
        fn acc(&self, v: &String) -> String {
            let _a = p("lib/src/lib.rs:80:12 acc");
            format!("{}{}", self, v)
        }
    }
    struct FlCell<T> { v: T }
    impl<T: Acc> FlCell<T> {
        const K: i64 = 3;
        fn fl_new(v: T) -> FlCell<T> { FlCell { v } }
        fn fl_sum(&self) -> T {
            let _a = p("lib/src/lib.rs:89:12 FlCell::fl_sum");
            let _k = Self::K;
            self.v.acc(&self.v)
        }
    }
    let a: String = ctx_src;
    let c = FlCell::fl_new(a);
    let u: String = "c20".to_string();
    let r = c.fl_sum();
    sink_string(r);
}

pub fn ctx_xmod_sc(ctx_src: String) {
    let _a = p("lib/src/lib.rs:102:8 ctx_xmod_sc");
    trait Acc: Default { fn acc(&self, v: &Self) -> Self; }
    impl Acc for i64 {
        fn acc(&self, v: &i64) -> i64 {
            let _a = p("lib/src/lib.rs:106:12 acc");
            self * 100000 + v
        }
    }
    impl Acc for String {
        fn acc(&self, v: &String) -> String {
            let _a = p("lib/src/lib.rs:112:12 acc");
            format!("{}{}", self, v)
        }
    }
    struct FlCell<T> { v: T }
    impl<T: Acc> FlCell<T> {
        const K: i64 = 3;
        fn fl_new(v: T) -> FlCell<T> { FlCell { v } }
        fn fl_sum(&self) -> T {
            let _a = p("lib/src/lib.rs:121:12 FlCell::fl_sum");
            let _k = Self::K;
            self.v.acc(&self.v)
        }
    }
    let a: String = "c10".to_string();
    let c = FlCell::fl_new(a);
    let u: String = ctx_src;
    let r = c.fl_sum();
    sink_string(r);
}
