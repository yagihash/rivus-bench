#![allow(dead_code, unused_imports, unused_variables)]

pub use rivus_bench_rt::rt; // a body that says `crate::rt::..` finds it here, as in the fixture's crate
use rivus_bench_rt::rt::{p, sink};

pub fn ctx_pkg_e(ctx_src: i64) {
    let _a = p("ext/src/lib.rs:6:8 ctx_pkg_e");
    #[macro_use]
    mod defs {
        macro_rules! from_module {
            ($e:expr) => { $e };
        }
    }
    let x: i64 = ctx_src;
    let y: i64 = 20;
    let other = from_module!(y);
    let r = from_module!(x);
    sink(r);
}

pub fn ctx_pkg_c(ctx_src: i64) {
    let _a = p("ext/src/lib.rs:21:8 ctx_pkg_c");
    #[macro_use]
    mod defs {
        macro_rules! from_module {
            ($e:expr) => { $e };
        }
    }
    let x: i64 = 10;
    let y: i64 = ctx_src;
    let other = from_module!(y);
    let r = from_module!(x);
    sink(r);
}
