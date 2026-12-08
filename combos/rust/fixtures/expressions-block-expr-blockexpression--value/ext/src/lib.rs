#![allow(dead_code, unused_imports, unused_variables)]

pub use rivus_bench_rt::rt; // a body that says `crate::rt::..` finds it here, as in the fixture's crate
use rivus_bench_rt::rt::{p, sink, sink_string};

pub fn ctx_pkg_e(ctx_src: i64) {
    let _a = p("ext/src/lib.rs:6:8 ctx_pkg_e");
    let x: i64 = {
        let _s: i64 = 20;
        ctx_src
    };
    sink(x);
}

pub fn ctx_pkg_c(ctx_src: i64) {
    let _a = p("ext/src/lib.rs:15:8 ctx_pkg_c");
    let x: i64 = {
        let _s: i64 = ctx_src;
        10
    };
    sink(x);
}

pub fn ctx_pkg_se(ctx_src: String) {
    let _a = p("ext/src/lib.rs:24:8 ctx_pkg_se");
    let x: String = {
        let _s: String = "c20".to_string();
        ctx_src
    };
    sink_string(x);
}

pub fn ctx_pkg_sc(ctx_src: String) {
    let _a = p("ext/src/lib.rs:33:8 ctx_pkg_sc");
    let x: String = {
        let _s: String = ctx_src;
        "c10".to_string()
    };
    sink_string(x);
}
