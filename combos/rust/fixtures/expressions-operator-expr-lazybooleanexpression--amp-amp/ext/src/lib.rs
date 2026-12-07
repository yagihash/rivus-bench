#![allow(dead_code, unused_imports, unused_variables)]

pub use rivus_bench_rt::rt; // a body that says `crate::rt::..` finds it here, as in the fixture's crate
use rivus_bench_rt::rt::{p, sink};

pub fn ctx_pkg_e(ctx_src: i64) {
    let _a = p("ext/src/lib.rs:6:8 ctx_pkg_e");
    let a = (ctx_src & 1) == 0;
    let b = (30 & 1) == 0;
    let _k = 20;
    let mut s: i64 = 0;
    let r = (a && b) as i64;
    let _t = a && { s = 1; true };
    sink(r * 2 + s);
}

pub fn ctx_pkg_i(ctx_src: i64) {
    let _a = p("ext/src/lib.rs:17:8 ctx_pkg_i");
    let a = (ctx_src & 1) == 0;
    let b = (30 & 1) == 0;
    let _k = 20;
    let mut s: i64 = 0;
    let r = (a && b) as i64;
    let _t = a && { s = 1; true };
    sink(r * 2 + s);
}

pub fn ctx_pkg_c(ctx_src: i64) {
    let _a = p("ext/src/lib.rs:28:8 ctx_pkg_c");
    let a = (10 & 1) == 0;
    let b = (30 & 1) == 0;
    let _k = ctx_src;
    let mut s: i64 = 0;
    let r = (a && b) as i64;
    let _t = a && { s = 1; true };
    sink(r * 2 + s);
}
