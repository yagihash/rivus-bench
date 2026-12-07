#![allow(dead_code, unused_imports, unused_variables)]

pub use rivus_bench_rt::rt; // a body that says `crate::rt::..` finds it here, as in the fixture's crate
use rivus_bench_rt::rt::{p, d, sink};

pub fn ctx_pkg_e(ctx_src: i64) {
    let _a = p("ext/src/lib.rs:6:8 ctx_pkg_e");
    let k: bool = d() || 30 < 0;
    let mut x: i64 = 20;
    let _u: i64 = 40;
    let mut i: i64 = 0;
    'outer: while i < 2 {
        i += 1;
        let mut j: i64 = 0;
        while j < 2 {
            j += 1;
            if k {
                continue 'outer;
            }
            x = ctx_src;
        }
    }
    sink(x);
}

pub fn ctx_pkg_i(ctx_src: i64) {
    let _a = p("ext/src/lib.rs:26:8 ctx_pkg_i");
    let k: bool = d() || ctx_src < 0;
    let mut x: i64 = 20;
    let _u: i64 = 40;
    let mut i: i64 = 0;
    'outer: while i < 2 {
        i += 1;
        let mut j: i64 = 0;
        while j < 2 {
            j += 1;
            if k {
                continue 'outer;
            }
            x = 10;
        }
    }
    sink(x);
}

pub fn ctx_pkg_c(ctx_src: i64) {
    let _a = p("ext/src/lib.rs:46:8 ctx_pkg_c");
    let k: bool = d() || 30 < 0;
    let mut x: i64 = 20;
    let _u: i64 = ctx_src;
    let mut i: i64 = 0;
    'outer: while i < 2 {
        i += 1;
        let mut j: i64 = 0;
        while j < 2 {
            j += 1;
            if k {
                continue 'outer;
            }
            x = 10;
        }
    }
    sink(x);
}
