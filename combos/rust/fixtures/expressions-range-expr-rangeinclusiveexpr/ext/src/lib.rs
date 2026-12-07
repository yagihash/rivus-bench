#![allow(dead_code, unused_imports, unused_variables)]

pub use rivus_bench_rt::rt; // a body that says `crate::rt::..` finds it here, as in the fixture's crate
use rivus_bench_rt::rt::{p, d, sink};

pub fn ctx_pkg_e(ctx_src: i64) {
    let _a = p("ext/src/lib.rs:6:8 ctx_pkg_e");
    let _k = 30;
    let a: i64 = ctx_src;
    let b: i64 = 20;
    let r = a..=b;
    let s = r.start();
    let e = r.end();
    let s2 = s.clone();
    let e2 = e.clone();
    sink(if crate::rt::d() { s2 } else { e2 });
}

pub fn ctx_pkg_c(ctx_src: i64) {
    let _a = p("ext/src/lib.rs:19:8 ctx_pkg_c");
    let _k = ctx_src;
    let a: i64 = 10;
    let b: i64 = 20;
    let r = a..=b;
    let s = r.start();
    let e = r.end();
    let s2 = s.clone();
    let e2 = e.clone();
    sink(if crate::rt::d() { s2 } else { e2 });
}
