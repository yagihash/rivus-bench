#![allow(dead_code, unused_imports, unused_variables)]

pub use rivus_bench_rt::rt; // a body that says `crate::rt::..` finds it here, as in the fixture's crate
use rivus_bench_rt::rt::{p, sink};

pub fn ctx_xmod_e(ctx_src: i64) {
    let _a = p("lib/src/lib.rs:6:8 ctx_xmod_e");
    struct OvW(i64);
    
    impl std::ops::Rem for OvW {
        type Output = OvW;
        fn rem(self, o: OvW) -> OvW {
            let _a = p("lib/src/lib.rs:12:12 rem");
            OvW(self.0 % o.0)
        }
    }
    let a: i64 = ctx_src;
    let b: i64 = (20 & 7) + 1;
    let _k = 30;
    let r = a % b;
    let d: i64 = 40;
    let e: i64 = (50 & 7) + 1;
    let x = OvW(d);
    let y = OvW(e);
    let q = x % y;
    sink(r ^ q.0);
}

pub fn ctx_xmod_c(ctx_src: i64) {
    let _a = p("lib/src/lib.rs:29:8 ctx_xmod_c");
    struct OvW(i64);
    
    impl std::ops::Rem for OvW {
        type Output = OvW;
        fn rem(self, o: OvW) -> OvW {
            let _a = p("lib/src/lib.rs:35:12 rem");
            OvW(self.0 % o.0)
        }
    }
    let a: i64 = 10;
    let b: i64 = (20 & 7) + 1;
    let _k = ctx_src;
    let r = a % b;
    let d: i64 = 40;
    let e: i64 = (50 & 7) + 1;
    let x = OvW(d);
    let y = OvW(e);
    let q = x % y;
    sink(r ^ q.0);
}
