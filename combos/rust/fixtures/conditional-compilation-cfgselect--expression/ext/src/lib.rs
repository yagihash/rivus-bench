#![allow(dead_code, unused_imports, unused_variables)]

pub use rivus_bench_rt::rt; // a body that says `crate::rt::..` finds it here, as in the fixture's crate
use rivus_bench_rt::rt::{p, sink};

pub fn ctx_pkg_e(ctx_src: i64) {
    let _a = p("ext/src/lib.rs:6:8 ctx_pkg_e");
    let n: i64 = cfg_select! {
        false => 10,
        true => ctx_src,
        _ => 0,
    };
    sink(n);
}

pub fn ctx_pkg_c(ctx_src: i64) {
    let _a = p("ext/src/lib.rs:16:8 ctx_pkg_c");
    let n: i64 = cfg_select! {
        false => ctx_src,
        true => 20,
        _ => 0,
    };
    sink(n);
}
