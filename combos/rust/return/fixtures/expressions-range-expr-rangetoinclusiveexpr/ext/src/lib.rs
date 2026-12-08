#![allow(dead_code, unused_imports, unused_variables)]

pub use rivus_bench_rt::rt; // a body that says `crate::rt::..` finds it here, as in the fixture's crate
use rivus_bench_rt::rt::{p};

pub fn ctx_pkg_e(ctx_src: i64) -> i64 {
    let _a = p("ext/src/lib.rs:6:8 ctx_pkg_e");
    let _k = 20;
    let b: i64 = ctx_src;
    let r = ..=b;
    r.end
}

pub fn ctx_pkg_c(ctx_src: i64) -> i64 {
    let _a = p("ext/src/lib.rs:14:8 ctx_pkg_c");
    let _k = ctx_src;
    let b: i64 = 10;
    let r = ..=b;
    r.end
}
