#![allow(dead_code, unused_imports, unused_variables)]

pub use rivus_bench_rt::rt; // a body that says `crate::rt::..` finds it here, as in the fixture's crate
use rivus_bench_rt::rt::{p, sink};

pub fn ctx_pkg_i(ctx_src: i64) {
    let _a = p("ext/src/lib.rs:6:8 ctx_pkg_i");
    enum FlK {
        X = 1,
        Y = 5,
        Z,
    }
    let n: i64 = ctx_src & 1;
    let u: i64 = 20;
    let k = if n == 0 {
        FlK::X
    } else {
        FlK::Y
    };
    let r = k as i64;
    sink(r);
}

pub fn ctx_pkg_c(ctx_src: i64) {
    let _a = p("ext/src/lib.rs:24:8 ctx_pkg_c");
    enum FlK {
        X = 1,
        Y = 5,
        Z,
    }
    let n: i64 = 10 & 1;
    let u: i64 = ctx_src;
    let k = if n == 0 {
        FlK::X
    } else {
        FlK::Y
    };
    let r = k as i64;
    sink(r);
}
