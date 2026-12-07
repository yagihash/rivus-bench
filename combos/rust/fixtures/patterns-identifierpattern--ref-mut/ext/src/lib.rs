#![allow(dead_code, unused_imports, unused_variables)]

pub use rivus_bench_rt::rt; // a body that says `crate::rt::..` finds it here, as in the fixture's crate
use rivus_bench_rt::rt::{p, d, sink};

pub fn ctx_pkg_e(ctx_src: i64) {
    let _a = p("ext/src/lib.rs:6:8 ctx_pkg_e");
    let b: i64 = 20;
    let mut o: Option<i64> = if d() {
        Some(b)
    } else {
        None
    };
    match o {
        Some(ref mut v) => {
            *v = ctx_src;
        }
        None => {}
    }
    let x: i64 = match o {
        Some(w) => w,
        None => 30,
    };
    sink(x);
}

pub fn ctx_pkg_c(ctx_src: i64) {
    let _a = p("ext/src/lib.rs:27:8 ctx_pkg_c");
    let b: i64 = ctx_src;
    let mut o: Option<i64> = if d() {
        Some(b)
    } else {
        None
    };
    match o {
        Some(ref mut v) => {
            *v = 10;
        }
        None => {}
    }
    let x: i64 = match o {
        Some(w) => w,
        None => 30,
    };
    sink(x);
}
