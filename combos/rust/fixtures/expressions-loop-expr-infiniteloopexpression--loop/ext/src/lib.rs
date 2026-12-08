#![allow(dead_code, unused_imports, unused_variables)]

pub use rivus_bench_rt::rt; // a body that says `crate::rt::..` finds it here, as in the fixture's crate
use rivus_bench_rt::rt::{p, d, sink, sink_string};

pub fn ctx_pkg_e(ctx_src: i64) {
    let _a = p("ext/src/lib.rs:6:8 ctx_pkg_e");
    let n: i64 = if d() || 30 < 0 {
        0
    } else {
        1
    };
    let mut x: i64 = 20;
    let _u: i64 = 40;
    let mut i: i64 = 0;
    loop {
        if i >= n {
            break;
        }
        x = ctx_src;
        i += 1;
    }
    sink(x);
}

pub fn ctx_pkg_i(ctx_src: i64) {
    let _a = p("ext/src/lib.rs:26:8 ctx_pkg_i");
    let n: i64 = if d() || ctx_src < 0 {
        0
    } else {
        1
    };
    let mut x: i64 = 20;
    let _u: i64 = 40;
    let mut i: i64 = 0;
    loop {
        if i >= n {
            break;
        }
        x = 10;
        i += 1;
    }
    sink(x);
}

pub fn ctx_pkg_c(ctx_src: i64) {
    let _a = p("ext/src/lib.rs:46:8 ctx_pkg_c");
    let n: i64 = if d() || 30 < 0 {
        0
    } else {
        1
    };
    let mut x: i64 = 20;
    let _u: i64 = ctx_src;
    let mut i: i64 = 0;
    loop {
        if i >= n {
            break;
        }
        x = 10;
        i += 1;
    }
    sink(x);
}

pub fn ctx_pkg_sc(ctx_src: String) {
    let _a = p("ext/src/lib.rs:66:8 ctx_pkg_sc");
    let n: i64 = if d() || 30 < 0 {
        0
    } else {
        1
    };
    let mut x: String = "c20".to_string();
    let _u: String = ctx_src;
    let mut i: i64 = 0;
    loop {
        if i >= n {
            break;
        }
        x = "c10".to_string();
        i += 1;
    }
    sink_string(x);
}
