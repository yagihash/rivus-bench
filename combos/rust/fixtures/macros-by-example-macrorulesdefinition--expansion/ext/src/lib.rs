#![allow(dead_code, unused_imports, unused_variables)]

pub use rivus_bench_rt::rt; // a body that says `crate::rt::..` finds it here, as in the fixture's crate
use rivus_bench_rt::rt::{p, sink};

pub fn ctx_pkg_e(ctx_src: i64) {
    let _a = p("ext/src/lib.rs:6:8 ctx_pkg_e");
    macro_rules! twice {
        ($e:expr) => { {
            let a = $e.clone();
            let b = $e.clone();
            a + &b
        } };
    }
    macro_rules! first {
        ($a:expr, $b:expr) => { $a };
    }
    let x: i64 = ctx_src;
    let y: i64 = 20;
    let r = twice!(x);
    let q = first!(r, y);
    sink(q);
}

pub fn ctx_pkg_c(ctx_src: i64) {
    let _a = p("ext/src/lib.rs:25:8 ctx_pkg_c");
    macro_rules! twice {
        ($e:expr) => { {
            let a = $e.clone();
            let b = $e.clone();
            a + &b
        } };
    }
    macro_rules! first {
        ($a:expr, $b:expr) => { $a };
    }
    let x: i64 = 10;
    let y: i64 = ctx_src;
    let r = twice!(x);
    let q = first!(r, y);
    sink(q);
}
