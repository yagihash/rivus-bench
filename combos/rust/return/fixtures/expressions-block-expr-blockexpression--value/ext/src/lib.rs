#![allow(dead_code, unused_imports, unused_variables)]

pub use rivus_bench_rt::rt; // a body that says `crate::rt::..` finds it here, as in the fixture's crate
use rivus_bench_rt::rt::{p};

pub fn ctx_pkg_e(ctx_src: i64) -> i64 {
    let _a = p("ext/src/lib.rs:6:8 ctx_pkg_e");
    let x: i64 = {
        let _s: i64 = 20;
        ctx_src
    };
    x
}

pub fn ctx_pkg_c(ctx_src: i64) -> i64 {
    let _a = p("ext/src/lib.rs:15:8 ctx_pkg_c");
    let x: i64 = {
        let _s: i64 = ctx_src;
        10
    };
    x
}
