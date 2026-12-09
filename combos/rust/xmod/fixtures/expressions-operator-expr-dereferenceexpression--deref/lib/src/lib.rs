#![allow(dead_code, unused_imports, unused_variables)]

pub use rivus_bench_rt::rt; // a body that says `crate::rt::..` finds it here, as in the fixture's crate
use rivus_bench_rt::rt::{p, sink, sink_string};

pub fn ctx_xmod_e(ctx_src: i64) {
    let _a = p("lib/src/lib.rs:6:8 ctx_xmod_e");
    struct OvR<T>(T);
    
    impl<T> std::ops::Deref for OvR<T> {
        type Target = T;
        fn deref(&self) -> &T {
            let _a = p("lib/src/lib.rs:12:12 deref");
            &self.0
        }
    }
    let a: i64 = ctx_src;
    let _k = 20;
    let w = OvR(a);
    let v = (*w).clone();
    sink(v);
}

pub fn ctx_xmod_c(ctx_src: i64) {
    let _a = p("lib/src/lib.rs:24:8 ctx_xmod_c");
    struct OvR<T>(T);
    
    impl<T> std::ops::Deref for OvR<T> {
        type Target = T;
        fn deref(&self) -> &T {
            let _a = p("lib/src/lib.rs:30:12 deref");
            &self.0
        }
    }
    let a: i64 = 10;
    let _k = ctx_src;
    let w = OvR(a);
    let v = (*w).clone();
    sink(v);
}

pub fn ctx_xmod_se(ctx_src: String) {
    let _a = p("lib/src/lib.rs:42:8 ctx_xmod_se");
    struct OvR<T>(T);
    
    impl<T> std::ops::Deref for OvR<T> {
        type Target = T;
        fn deref(&self) -> &T {
            let _a = p("lib/src/lib.rs:48:12 deref");
            &self.0
        }
    }
    let a: String = ctx_src;
    let _k = "c20".to_string();
    let w = OvR(a);
    let v = (*w).clone();
    sink_string(v);
}

pub fn ctx_xmod_sc(ctx_src: String) {
    let _a = p("lib/src/lib.rs:60:8 ctx_xmod_sc");
    struct OvR<T>(T);
    
    impl<T> std::ops::Deref for OvR<T> {
        type Target = T;
        fn deref(&self) -> &T {
            let _a = p("lib/src/lib.rs:66:12 deref");
            &self.0
        }
    }
    let a: String = "c10".to_string();
    let _k = ctx_src;
    let w = OvR(a);
    let v = (*w).clone();
    sink_string(v);
}
