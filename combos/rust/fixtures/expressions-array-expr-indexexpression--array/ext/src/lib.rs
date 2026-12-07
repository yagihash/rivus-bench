#![allow(dead_code, unused_imports, unused_variables)]

pub use rivus_bench_rt::rt; // a body that says `crate::rt::..` finds it here, as in the fixture's crate
use rivus_bench_rt::rt::{p, d, sink};

pub fn ctx_pkg_e(ctx_src: i64) {
    let _a = p("ext/src/lib.rs:6:8 ctx_pkg_e");
    let _k = 40;
    let x = ctx_src;
    let y = 20;
    let a = [x, y];
    let i = ((30 / 10) & 1) as usize;
    let f = a[0].clone();
    let t = a[i].clone();
    let r = if crate::rt::d() { f } else { t };
    sink(r);
}

pub fn ctx_pkg_i(ctx_src: i64) {
    let _a = p("ext/src/lib.rs:19:8 ctx_pkg_i");
    let _k = 40;
    let x = 10;
    let y = 20;
    let a = [x, y];
    let i = ((ctx_src / 10) & 1) as usize;
    let f = a[0].clone();
    let t = a[i].clone();
    let r = if crate::rt::d() { f } else { t };
    sink(r);
}

pub fn ctx_pkg_c(ctx_src: i64) {
    let _a = p("ext/src/lib.rs:32:8 ctx_pkg_c");
    let _k = ctx_src;
    let x = 10;
    let y = 20;
    let a = [x, y];
    let i = ((30 / 10) & 1) as usize;
    let f = a[0].clone();
    let t = a[i].clone();
    let r = if crate::rt::d() { f } else { t };
    sink(r);
}
