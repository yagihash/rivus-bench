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
        fn fl_add(&mut self, n: T) {
            let _a = p("lib/src/lib.rs:25:12 FlCell::fl_add");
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
        fn fl_add(&mut self, n: T) {
            let _a = p("lib/src/lib.rs:57:12 FlCell::fl_add");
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
        fn fl_add(&mut self, n: T) {
            let _a = p("lib/src/lib.rs:89:12 FlCell::fl_add");
            let o = std::mem::take(&mut self.v);
            self.v = o.acc(&n);
        }
    }
    let mut c = FlCell { v: ctx_src };
    let n: String = "c20".to_string();
    let u: String = "c30".to_string();
    c.fl_add(n);
    sink_string(c.v.clone());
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
        fn fl_add(&mut self, n: T) {
            let _a = p("lib/src/lib.rs:121:12 FlCell::fl_add");
            let o = std::mem::take(&mut self.v);
            self.v = o.acc(&n);
        }
    }
    let mut c = FlCell { v: "c10".to_string() };
    let n: String = "c20".to_string();
    let u: String = ctx_src;
    c.fl_add(n);
    sink_string(c.v.clone());
}
