#![allow(dead_code, unused_imports, unused_variables)]

pub use rivus_bench_rt::rt; // a body that says `crate::rt::..` finds it here, as in the fixture's crate
use rivus_bench_rt::rt::{p, sink};

pub fn ctx_pkg_e(ctx_src: i64) {
    let _a = p("ext/src/lib.rs:6:8 ctx_pkg_e");
    let a: i64 = ctx_src;
    let b: i64 = 20;
    let mut x: &i64 = &a;
    let r: &&i64 = &x;
    let &y = r;
    x = &b;
    let _u: i64 = 30;
    let z: i64 = y.clone() + x;
    sink(z);
}

pub fn ctx_pkg_c(ctx_src: i64) {
    let _a = p("ext/src/lib.rs:19:8 ctx_pkg_c");
    let a: i64 = 10;
    let b: i64 = 20;
    let mut x: &i64 = &a;
    let r: &&i64 = &x;
    let &y = r;
    x = &b;
    let _u: i64 = ctx_src;
    let z: i64 = y.clone() + x;
    sink(z);
}
