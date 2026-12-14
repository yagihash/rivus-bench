#![allow(dead_code, unused_imports, unused_variables)]

pub use rivus_bench_rt::rt; // a body that says `crate::rt::..` finds it here, as in the fixture's crate
use rivus_bench_rt::rt::{p, sink};

pub fn ctx_xmod_e(ctx_src: i64) {
    let _a = p("lib/src/lib.rs:6:8 ctx_xmod_e");
    let x: i64 = match ctx_src {
        n @ 100.. => n,
        _ => 10,
    };
    let _u: i64 = 30;
    sink(x);
}

pub fn ctx_xmod_c(ctx_src: i64) {
    let _a = p("lib/src/lib.rs:16:8 ctx_xmod_c");
    let x: i64 = match 20 {
        n @ 100.. => n,
        _ => 10,
    };
    let _u: i64 = ctx_src;
    sink(x);
}
