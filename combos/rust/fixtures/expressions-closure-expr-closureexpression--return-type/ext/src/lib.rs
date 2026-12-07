#![allow(dead_code, unused_imports, unused_variables)]

pub use rivus_bench_rt::rt; // a body that says `crate::rt::..` finds it here, as in the fixture's crate
use rivus_bench_rt::rt::{p, sink};

pub fn ctx_pkg_e(ctx_src: i64) {
    let _a = p("ext/src/lib.rs:6:8 ctx_pkg_e");
    let u: i64 = 20;
    let f = |x: i64| -> i64 {
        let _a = p("ext/src/lib.rs:9:13 closure");
        x
    };
    let a: i64 = ctx_src;
    let r = f(a);
    sink(r);
}

pub fn ctx_pkg_c(ctx_src: i64) {
    let _a = p("ext/src/lib.rs:18:8 ctx_pkg_c");
    let u: i64 = ctx_src;
    let f = |x: i64| -> i64 {
        let _a = p("ext/src/lib.rs:21:13 closure");
        x
    };
    let a: i64 = 10;
    let r = f(a);
    sink(r);
}
