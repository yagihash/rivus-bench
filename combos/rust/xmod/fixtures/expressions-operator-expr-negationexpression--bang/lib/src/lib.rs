#![allow(dead_code, unused_imports, unused_variables)]

pub use rivus_bench_rt::rt; // a body that says `crate::rt::..` finds it here, as in the fixture's crate
use rivus_bench_rt::rt::{p, sink};

pub fn ctx_xmod_e(ctx_src: i64) {
    let _a = p("lib/src/lib.rs:6:8 ctx_xmod_e");
    struct OvN(i64);
    
    impl std::ops::Not for OvN {
        type Output = OvN;
        fn not(self) -> OvN {
            let _a = p("lib/src/lib.rs:12:12 not");
            OvN(!self.0)
        }
    }
    let a: i64 = ctx_src;
    let _k = 20;
    let r = !a;
    let c: i64 = 30;
    let w = OvN(c);
    let q = !w;
    sink(r ^ q.0);
}

pub fn ctx_xmod_c(ctx_src: i64) {
    let _a = p("lib/src/lib.rs:26:8 ctx_xmod_c");
    struct OvN(i64);
    
    impl std::ops::Not for OvN {
        type Output = OvN;
        fn not(self) -> OvN {
            let _a = p("lib/src/lib.rs:32:12 not");
            OvN(!self.0)
        }
    }
    let a: i64 = 10;
    let _k = ctx_src;
    let r = !a;
    let c: i64 = 30;
    let w = OvN(c);
    let q = !w;
    sink(r ^ q.0);
}
