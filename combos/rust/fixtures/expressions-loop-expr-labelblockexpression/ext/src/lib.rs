#![allow(dead_code, unused_imports, unused_variables)]

pub use rivus_bench_rt::rt; // a body that says `crate::rt::..` finds it here, as in the fixture's crate
use rivus_bench_rt::rt::{p, d, sink, sink_string};

pub fn ctx_pkg_e(ctx_src: i64) {
    let _a = p("ext/src/lib.rs:6:8 ctx_pkg_e");
    let k: bool = d() || 30 < 0;
    let mut x: i64 = 20;
    let _u: i64 = 40;
    'b: {
        if k {
            break 'b;
        }
        x = ctx_src;
    }
    sink(x);
}

pub fn ctx_pkg_i(ctx_src: i64) {
    let _a = p("ext/src/lib.rs:20:8 ctx_pkg_i");
    let k: bool = d() || ctx_src < 0;
    let mut x: i64 = 20;
    let _u: i64 = 40;
    'b: {
        if k {
            break 'b;
        }
        x = 10;
    }
    sink(x);
}

pub fn ctx_pkg_c(ctx_src: i64) {
    let _a = p("ext/src/lib.rs:34:8 ctx_pkg_c");
    let k: bool = d() || 30 < 0;
    let mut x: i64 = 20;
    let _u: i64 = ctx_src;
    'b: {
        if k {
            break 'b;
        }
        x = 10;
    }
    sink(x);
}

pub fn ctx_pkg_se(ctx_src: String) {
    let _a = p("ext/src/lib.rs:48:8 ctx_pkg_se");
    let k: bool = d() || 30 < 0;
    let mut x: String = "c20".to_string();
    let _u: String = "c40".to_string();
    'b: {
        if k {
            break 'b;
        }
        x = ctx_src;
    }
    sink_string(x);
}

pub fn ctx_pkg_sc(ctx_src: String) {
    let _a = p("ext/src/lib.rs:62:8 ctx_pkg_sc");
    let k: bool = d() || 30 < 0;
    let mut x: String = "c20".to_string();
    let _u: String = ctx_src;
    'b: {
        if k {
            break 'b;
        }
        x = "c10".to_string();
    }
    sink_string(x);
}
