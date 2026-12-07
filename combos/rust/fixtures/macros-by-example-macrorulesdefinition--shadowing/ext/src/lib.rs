#![allow(dead_code, unused_imports, unused_variables)]

pub use rivus_bench_rt::rt; // a body that says `crate::rt::..` finds it here, as in the fixture's crate
use rivus_bench_rt::rt::{p, sink};

pub fn ctx_pkg_e(ctx_src: i64) {
    let _a = p("ext/src/lib.rs:6:8 ctx_pkg_e");
    let x: i64 = ctx_src;
    let y: i64 = 20;
    macro_rules! which {
        ($e:expr) => { -5 };
    }
    let first = which!(y);
    macro_rules! which {
        ($e:expr) => { $e };
    }
    let second = which!(x);
    sink(first + &second);
}

pub fn ctx_pkg_c(ctx_src: i64) {
    let _a = p("ext/src/lib.rs:21:8 ctx_pkg_c");
    let x: i64 = 10;
    let y: i64 = ctx_src;
    macro_rules! which {
        ($e:expr) => { -5 };
    }
    let first = which!(y);
    macro_rules! which {
        ($e:expr) => { $e };
    }
    let second = which!(x);
    sink(first + &second);
}
