#![allow(dead_code, unused_imports, unused_variables)]

pub use rivus_bench_rt::rt; // a body that says `crate::rt::..` finds it here, as in the fixture's crate
use rivus_bench_rt::rt::{p, sink};

pub fn ctx_pkg_e(ctx_src: i64) {
    let _a = p("ext/src/lib.rs:6:8 ctx_pkg_e");
    macro_rules! sum {
        ($n:expr) => { $n };
        ($n:expr, $($rest:expr),+) => { $n + &sum!($($rest),+) };
    }
    let x: i64 = ctx_src;
    let y: i64 = 20;
    let z: i64 = 30;
    let u: i64 = 40;
    let other = sum!(u);
    let r = sum!(x, y, z);
    sink(r);
}

pub fn ctx_pkg_c(ctx_src: i64) {
    let _a = p("ext/src/lib.rs:21:8 ctx_pkg_c");
    macro_rules! sum {
        ($n:expr) => { $n };
        ($n:expr, $($rest:expr),+) => { $n + &sum!($($rest),+) };
    }
    let x: i64 = 10;
    let y: i64 = 20;
    let z: i64 = 30;
    let u: i64 = ctx_src;
    let other = sum!(u);
    let r = sum!(x, y, z);
    sink(r);
}
