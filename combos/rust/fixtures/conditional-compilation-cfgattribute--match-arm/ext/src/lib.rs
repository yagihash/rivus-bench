#![allow(dead_code, unused_imports, unused_variables)]

pub use rivus_bench_rt::rt; // a body that says `crate::rt::..` finds it here, as in the fixture's crate
use rivus_bench_rt::rt::{p, sink};

pub fn ctx_pkg_e(ctx_src: i64) {
    let _a = p("ext/src/lib.rs:6:8 ctx_pkg_e");
    let n: i64 = 1;
    let r: i64 = match n {
        #[cfg(any())]
        1 => 10,
        #[cfg(all())]
        1 => ctx_src,
        _ => 0,
    };
    sink(r);
}

pub fn ctx_pkg_c(ctx_src: i64) {
    let _a = p("ext/src/lib.rs:19:8 ctx_pkg_c");
    let n: i64 = 1;
    let r: i64 = match n {
        #[cfg(any())]
        1 => ctx_src,
        #[cfg(all())]
        1 => 20,
        _ => 0,
    };
    sink(r);
}
