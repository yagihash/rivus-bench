#![allow(dead_code, unused_imports, unused_variables)]

pub use rivus_bench_rt::rt; // a body that says `crate::rt::..` finds it here, as in the fixture's crate
use rivus_bench_rt::rt::{p, sink};

pub fn ctx_pkg_e(ctx_src: i64) {
    let _a = p("ext/src/lib.rs:6:8 ctx_pkg_e");
    struct W<T>(T, T);
    let a: i64 = ctx_src;
    let b: i64 = 20;
    let w = W(a, b);
    let _u: i64 = 30;
    let W(p, q) = w;
    let z: i64 = p + &q;
    sink(z);
}

pub fn ctx_pkg_c(ctx_src: i64) {
    let _a = p("ext/src/lib.rs:18:8 ctx_pkg_c");
    struct W<T>(T, T);
    let a: i64 = 10;
    let b: i64 = 20;
    let w = W(a, b);
    let _u: i64 = ctx_src;
    let W(p, q) = w;
    let z: i64 = p + &q;
    sink(z);
}
