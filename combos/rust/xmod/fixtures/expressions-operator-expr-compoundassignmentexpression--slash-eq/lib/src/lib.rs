#![allow(dead_code, unused_imports, unused_variables)]

pub use rivus_bench_rt::rt; // a body that says `crate::rt::..` finds it here, as in the fixture's crate
use rivus_bench_rt::rt::{p, sink};

pub fn ctx_xmod_e(ctx_src: i64) {
    let _a = p("lib/src/lib.rs:6:8 ctx_xmod_e");
    struct OvA(i64);
    
    impl std::ops::DivAssign for OvA {
        fn div_assign(&mut self, o: OvA) {
            let _a = p("lib/src/lib.rs:11:12 div_assign");
            self.0 /= o.0;
        }
    }
    let mut x: i64 = ctx_src;
    let y: i64 = (20 & 7) + 1;
    let _k = 30;
    x /= y;
    let d: i64 = 40;
    let e: i64 = (50 & 7) + 1;
    let mut w = OvA(d);
    let v = OvA(e);
    w /= v;
    sink(x ^ w.0);
}

pub fn ctx_xmod_c(ctx_src: i64) {
    let _a = p("lib/src/lib.rs:28:8 ctx_xmod_c");
    struct OvA(i64);
    
    impl std::ops::DivAssign for OvA {
        fn div_assign(&mut self, o: OvA) {
            let _a = p("lib/src/lib.rs:33:12 div_assign");
            self.0 /= o.0;
        }
    }
    let mut x: i64 = 10;
    let y: i64 = (20 & 7) + 1;
    let _k = ctx_src;
    x /= y;
    let d: i64 = 40;
    let e: i64 = (50 & 7) + 1;
    let mut w = OvA(d);
    let v = OvA(e);
    w /= v;
    sink(x ^ w.0);
}
