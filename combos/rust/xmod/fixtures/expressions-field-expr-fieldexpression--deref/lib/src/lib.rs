#![allow(dead_code, unused_imports, unused_variables)]

pub use rivus_bench_rt::rt; // a body that says `crate::rt::..` finds it here, as in the fixture's crate
use rivus_bench_rt::rt::{p, sink, sink_string};

pub fn ctx_xmod_e(ctx_src: i64) {
    let _a = p("lib/src/lib.rs:6:8 ctx_xmod_e");
    struct OvS<T> {
        f: T,
        g: T,
    }
    
    struct OvW<T>(OvS<T>);
    
    impl<T> std::ops::Deref for OvW<T> {
        type Target = OvS<T>;
        fn deref(&self) -> &OvS<T> {
            let _a = p("lib/src/lib.rs:17:12 deref");
            &self.0
        }
    }
    let a = ctx_src;
    let b = 20;
    let s = OvS { f: a, g: b };
    let w = OvW(s);
    let r = w.f.clone();
    sink(r);
}

pub fn ctx_xmod_c(ctx_src: i64) {
    let _a = p("lib/src/lib.rs:30:8 ctx_xmod_c");
    struct OvS<T> {
        f: T,
        g: T,
    }
    
    struct OvW<T>(OvS<T>);
    
    impl<T> std::ops::Deref for OvW<T> {
        type Target = OvS<T>;
        fn deref(&self) -> &OvS<T> {
            let _a = p("lib/src/lib.rs:41:12 deref");
            &self.0
        }
    }
    let a = 10;
    let b = ctx_src;
    let s = OvS { f: a, g: b };
    let w = OvW(s);
    let r = w.f.clone();
    sink(r);
}

pub fn ctx_xmod_se(ctx_src: String) {
    let _a = p("lib/src/lib.rs:54:8 ctx_xmod_se");
    struct OvS<T> {
        f: T,
        g: T,
    }
    
    struct OvW<T>(OvS<T>);
    
    impl<T> std::ops::Deref for OvW<T> {
        type Target = OvS<T>;
        fn deref(&self) -> &OvS<T> {
            let _a = p("lib/src/lib.rs:65:12 deref");
            &self.0
        }
    }
    let a = ctx_src;
    let b = "c20".to_string();
    let s = OvS { f: a, g: b };
    let w = OvW(s);
    let r = w.f.clone();
    sink_string(r);
}

pub fn ctx_xmod_sc(ctx_src: String) {
    let _a = p("lib/src/lib.rs:78:8 ctx_xmod_sc");
    struct OvS<T> {
        f: T,
        g: T,
    }
    
    struct OvW<T>(OvS<T>);
    
    impl<T> std::ops::Deref for OvW<T> {
        type Target = OvS<T>;
        fn deref(&self) -> &OvS<T> {
            let _a = p("lib/src/lib.rs:89:12 deref");
            &self.0
        }
    }
    let a = "c10".to_string();
    let b = ctx_src;
    let s = OvS { f: a, g: b };
    let w = OvW(s);
    let r = w.f.clone();
    sink_string(r);
}
