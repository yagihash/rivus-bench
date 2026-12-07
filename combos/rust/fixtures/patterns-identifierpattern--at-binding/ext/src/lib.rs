#![allow(dead_code, unused_imports, unused_variables)]

pub use rivus_bench_rt::rt; // a body that says `crate::rt::..` finds it here, as in the fixture's crate
use rivus_bench_rt::rt::{p, d, sink};

pub fn ctx_pkg_e(ctx_src: i64) {
    let _a = p("ext/src/lib.rs:6:8 ctx_pkg_e");
    let c: i64 = ctx_src;
    let k: bool = d();
    let x: i64 = match (c, k) {
        n @ (_, true) => n.0,
        _ => 10,
    };
    let _u: i64 = 30;
    sink(x);
}

pub fn ctx_pkg_c(ctx_src: i64) {
    let _a = p("ext/src/lib.rs:18:8 ctx_pkg_c");
    let c: i64 = 20;
    let k: bool = d();
    let x: i64 = match (c, k) {
        n @ (_, true) => n.0,
        _ => 10,
    };
    let _u: i64 = ctx_src;
    sink(x);
}
