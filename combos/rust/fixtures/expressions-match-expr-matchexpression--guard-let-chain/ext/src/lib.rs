#![allow(dead_code, unused_imports, unused_variables)]

pub use rivus_bench_rt::rt; // a body that says `crate::rt::..` finds it here, as in the fixture's crate
use rivus_bench_rt::rt::{p, d, sink};

pub fn ctx_pkg_e(ctx_src: i64) {
    let _a = p("ext/src/lib.rs:6:8 ctx_pkg_e");
    let a: i64 = ctx_src;
    let b: i64 = 20;
    let o: Option<i64> = if d() {
        Some(a)
    } else {
        None
    };
    let g: Option<i64> = if d() {
        Some(b)
    } else {
        None
    };
    let x: i64 = match o {
        Some(v) if let Some(w) = &g => v + w,
        Some(v) => v,
        None => 30,
    };
    let _u: i64 = 40;
    sink(x);
}

pub fn ctx_pkg_c(ctx_src: i64) {
    let _a = p("ext/src/lib.rs:29:8 ctx_pkg_c");
    let a: i64 = 10;
    let b: i64 = 20;
    let o: Option<i64> = if d() {
        Some(a)
    } else {
        None
    };
    let g: Option<i64> = if d() {
        Some(b)
    } else {
        None
    };
    let x: i64 = match o {
        Some(v) if let Some(w) = &g => v + w,
        Some(v) => v,
        None => 30,
    };
    let _u: i64 = ctx_src;
    sink(x);
}
