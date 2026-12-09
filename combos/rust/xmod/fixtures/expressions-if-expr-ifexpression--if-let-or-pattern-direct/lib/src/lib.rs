#![allow(dead_code, unused_imports, unused_variables)]

pub use rivus_bench_rt::rt; // a body that says `crate::rt::..` finds it here, as in the fixture's crate
use rivus_bench_rt::rt::{p, d, sink};

pub fn ctx_xmod_e(ctx_src: i64) {
    let _a = p("lib/src/lib.rs:6:8 ctx_xmod_e");
    let r: Result<i64, i64> = if d() {
        Ok(ctx_src)
    } else {
        Err(20)
    };
    let o: Option<Result<i64, i64>> = if d() {
        Some(r)
    } else {
        None
    };
    let _u: i64 = 30;
    let x: i64 = if let Some(Ok(v) | Err(v)) = o {
        v
    } else {
        0
    };
    sink(x);
}

pub fn ctx_xmod_c(ctx_src: i64) {
    let _a = p("lib/src/lib.rs:27:8 ctx_xmod_c");
    let r: Result<i64, i64> = if d() {
        Ok(10)
    } else {
        Err(20)
    };
    let o: Option<Result<i64, i64>> = if d() {
        Some(r)
    } else {
        None
    };
    let _u: i64 = ctx_src;
    let x: i64 = if let Some(Ok(v) | Err(v)) = o {
        v
    } else {
        0
    };
    sink(x);
}
