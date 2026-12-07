#![allow(dead_code, unused_imports, unused_variables)]

pub use rivus_bench_rt::rt; // a body that says `crate::rt::..` finds it here, as in the fixture's crate
use rivus_bench_rt::rt::{p, d, sink};

pub fn ctx_pkg_e(ctx_src: i64) {
    let _a = p("ext/src/lib.rs:6:8 ctx_pkg_e");
    let x: i64;
    if d() || 30 < 0 {
        x = ctx_src;
    } else {
        x = 20;
    }
    let _u: i64 = 40;
    sink(x);
}

pub fn ctx_pkg_i(ctx_src: i64) {
    let _a = p("ext/src/lib.rs:18:8 ctx_pkg_i");
    let x: i64;
    if d() || ctx_src < 0 {
        x = 10;
    } else {
        x = 20;
    }
    let _u: i64 = 40;
    sink(x);
}

pub fn ctx_pkg_c(ctx_src: i64) {
    let _a = p("ext/src/lib.rs:30:8 ctx_pkg_c");
    let x: i64;
    if d() || 30 < 0 {
        x = 10;
    } else {
        x = 20;
    }
    let _u: i64 = ctx_src;
    sink(x);
}
