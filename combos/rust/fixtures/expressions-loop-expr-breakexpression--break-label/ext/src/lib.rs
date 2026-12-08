#![allow(dead_code, unused_imports, unused_variables)]

pub use rivus_bench_rt::rt; // a body that says `crate::rt::..` finds it here, as in the fixture's crate
use rivus_bench_rt::rt::{p, d, sink, sink_string};

pub fn ctx_pkg_e(ctx_src: i64) {
    let _a = p("ext/src/lib.rs:6:8 ctx_pkg_e");
    let k: bool = d() || 30 < 0;
    let _u: i64 = 40;
    let mut x: i64;
    'outer: loop {
        loop {
            x = ctx_src;
            if k {
                break 'outer;
            }
            break;
        }
        x = 20;
        break;
    }
    sink(x);
}

pub fn ctx_pkg_i(ctx_src: i64) {
    let _a = p("ext/src/lib.rs:25:8 ctx_pkg_i");
    let k: bool = d() || ctx_src < 0;
    let _u: i64 = 40;
    let mut x: i64;
    'outer: loop {
        loop {
            x = 10;
            if k {
                break 'outer;
            }
            break;
        }
        x = 20;
        break;
    }
    sink(x);
}

pub fn ctx_pkg_c(ctx_src: i64) {
    let _a = p("ext/src/lib.rs:44:8 ctx_pkg_c");
    let k: bool = d() || 30 < 0;
    let _u: i64 = ctx_src;
    let mut x: i64;
    'outer: loop {
        loop {
            x = 10;
            if k {
                break 'outer;
            }
            break;
        }
        x = 20;
        break;
    }
    sink(x);
}

pub fn ctx_pkg_se(ctx_src: String) {
    let _a = p("ext/src/lib.rs:63:8 ctx_pkg_se");
    let k: bool = d() || 30 < 0;
    let _u: String = "c40".to_string();
    let mut x: String;
    'outer: loop {
        loop {
            x = ctx_src;
            if k {
                break 'outer;
            }
            break;
        }
        x = "c20".to_string();
        break;
    }
    sink_string(x);
}

pub fn ctx_pkg_sc(ctx_src: String) {
    let _a = p("ext/src/lib.rs:82:8 ctx_pkg_sc");
    let k: bool = d() || 30 < 0;
    let _u: String = ctx_src;
    let mut x: String;
    'outer: loop {
        loop {
            x = "c10".to_string();
            if k {
                break 'outer;
            }
            break;
        }
        x = "c20".to_string();
        break;
    }
    sink_string(x);
}
