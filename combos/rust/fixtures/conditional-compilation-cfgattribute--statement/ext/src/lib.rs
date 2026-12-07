#![allow(dead_code, unused_imports, unused_variables)]

pub use rivus_bench_rt::rt; // a body that says `crate::rt::..` finds it here, as in the fixture's crate
use rivus_bench_rt::rt::{p, sink};

pub fn ctx_pkg_e(ctx_src: i64) {
    let _a = p("ext/src/lib.rs:6:8 ctx_pkg_e");
    #[cfg(any())]
    let v: i64 = 10;
    #[cfg(all())]
    let v: i64 = ctx_src;
    sink(v);
}

pub fn ctx_pkg_c(ctx_src: i64) {
    let _a = p("ext/src/lib.rs:15:8 ctx_pkg_c");
    #[cfg(any())]
    let v: i64 = ctx_src;
    #[cfg(all())]
    let v: i64 = 20;
    sink(v);
}
