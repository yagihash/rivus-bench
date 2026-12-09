#![allow(dead_code, unused_imports, unused_variables)]

pub use rivus_bench_rt::rt; // a body that says `crate::rt::..` finds it here, as in the fixture's crate
use rivus_bench_rt::rt::{p, sink};

pub fn ctx_xmod_e(ctx_src: i64) {
    let _a = p("lib/src/lib.rs:6:8 ctx_xmod_e");
    let _k = 20;
    let x: i64 = ctx_src;
    let a = [x; 3];
    let r = a[2];
    sink(r);
}

pub fn ctx_xmod_c(ctx_src: i64) {
    let _a = p("lib/src/lib.rs:15:8 ctx_xmod_c");
    let _k = ctx_src;
    let x: i64 = 10;
    let a = [x; 3];
    let r = a[2];
    sink(r);
}
