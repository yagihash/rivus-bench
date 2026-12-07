#![allow(dead_code, unused_imports, unused_variables)]

pub use rivus_bench_rt::rt; // a body that says `crate::rt::..` finds it here, as in the fixture's crate
use rivus_bench_rt::rt::{p, sink};

pub fn ctx_pkg_e(ctx_src: i64) {
    let _a = p("ext/src/lib.rs:6:8 ctx_pkg_e");
    fn inner(v: i64, w: i64) -> i64 {
        let _a = p("ext/src/lib.rs:8:8 inner");
        let _w = w;
        v
    }
    let a: i64 = ctx_src;
    let u: i64 = 20;
    let r = inner(a, u);
    sink(r);
}

pub fn ctx_pkg_c(ctx_src: i64) {
    let _a = p("ext/src/lib.rs:19:8 ctx_pkg_c");
    fn inner(v: i64, w: i64) -> i64 {
        let _a = p("ext/src/lib.rs:21:8 inner");
        let _w = w;
        v
    }
    let a: i64 = 10;
    let u: i64 = ctx_src;
    let r = inner(a, u);
    sink(r);
}
