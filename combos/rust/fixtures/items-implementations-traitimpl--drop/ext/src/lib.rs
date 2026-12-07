#![allow(dead_code, unused_imports, unused_variables)]

pub use rivus_bench_rt::rt; // a body that says `crate::rt::..` finds it here, as in the fixture's crate
use rivus_bench_rt::rt::{p, sink};

pub fn ctx_pkg_i(ctx_src: i64) {
    let _a = p("ext/src/lib.rs:6:8 ctx_pkg_i");
    struct FlD { v: i64 }
    impl Drop for FlD {
        fn drop(&mut self) {
            let _a = p("ext/src/lib.rs:10:12 drop");
            let v = self.v.clone();
            sink(v);
        }
    }
    let u: i64 = 20;
    let x = FlD { v: ctx_src };
}

pub fn ctx_pkg_c(ctx_src: i64) {
    let _a = p("ext/src/lib.rs:20:8 ctx_pkg_c");
    struct FlD { v: i64 }
    impl Drop for FlD {
        fn drop(&mut self) {
            let _a = p("ext/src/lib.rs:24:12 drop");
            let v = self.v.clone();
            sink(v);
        }
    }
    let u: i64 = ctx_src;
    let x = FlD { v: 10 };
}
