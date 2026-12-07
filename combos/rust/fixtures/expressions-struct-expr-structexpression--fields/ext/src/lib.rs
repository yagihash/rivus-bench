#![allow(dead_code, unused_imports, unused_variables)]

pub use rivus_bench_rt::rt; // a body that says `crate::rt::..` finds it here, as in the fixture's crate
use rivus_bench_rt::rt::{p, d, sink};

pub fn ctx_pkg_e(ctx_src: i64) {
    let _a = p("ext/src/lib.rs:6:8 ctx_pkg_e");
    struct OvS<T> {
        f: T,
        g: T,
    }
    let _k = 30;
    let a: i64 = ctx_src;
    let b: i64 = 20;
    let s = OvS { f: a, g: b };
    sink(if crate::rt::d() { s.f } else { s.g });
}

pub fn ctx_pkg_c(ctx_src: i64) {
    let _a = p("ext/src/lib.rs:19:8 ctx_pkg_c");
    struct OvS<T> {
        f: T,
        g: T,
    }
    let _k = ctx_src;
    let a: i64 = 10;
    let b: i64 = 20;
    let s = OvS { f: a, g: b };
    sink(if crate::rt::d() { s.f } else { s.g });
}
