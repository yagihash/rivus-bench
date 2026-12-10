#![allow(dead_code, unused_imports, unused_variables)]

pub use rivus_bench_rt::rt; // a body that says `crate::rt::..` finds it here, as in the fixture's crate
use rivus_bench_rt::rt::{p};

pub fn ctx_pkg_e(ctx_src: i64) -> i64 {
    let _a = p("ext/src/lib.rs:6:8 ctx_pkg_e");
    fn ov_first<T>(a: T, _b: T) -> T {
        let _a = p("ext/src/lib.rs:8:8 ov_first");
        a
    }
    let a: i64 = ctx_src;
    let b: i64 = 20;
    let apply = |f: fn(i64, i64) -> i64, x: i64, y: i64| {
        let _a = p("ext/src/lib.rs:14:17 closure");
        f(x, y)
    };
    let r = apply(ov_first, a, b);
    r
}

pub fn ctx_pkg_c(ctx_src: i64) -> i64 {
    let _a = p("ext/src/lib.rs:22:8 ctx_pkg_c");
    fn ov_first<T>(a: T, _b: T) -> T {
        let _a = p("ext/src/lib.rs:24:8 ov_first");
        a
    }
    let a: i64 = 10;
    let b: i64 = ctx_src;
    let apply = |f: fn(i64, i64) -> i64, x: i64, y: i64| {
        let _a = p("ext/src/lib.rs:30:17 closure");
        f(x, y)
    };
    let r = apply(ov_first, a, b);
    r
}
