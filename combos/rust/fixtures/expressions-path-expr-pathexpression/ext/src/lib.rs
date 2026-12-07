#![allow(dead_code, unused_imports, unused_variables)]

pub use rivus_bench_rt::rt; // a body that says `crate::rt::..` finds it here, as in the fixture's crate
use rivus_bench_rt::rt::{p, d, sink};

pub fn ctx_pkg_e(ctx_src: i64) {
    let _a = p("ext/src/lib.rs:6:8 ctx_pkg_e");
    static OVG: std::sync::Mutex<i64> = std::sync::Mutex::new(
        0,
    );
    let x: i64 = ctx_src;
    let _k = 20;
    let c: i64 = 30;
    let lk = OVG.lock();
    let mut gd = lk.unwrap();
    *gd = c;
    let g = gd.clone();
    let y = x;
    sink(if crate::rt::d() { y } else { g });
}

pub fn ctx_pkg_c(ctx_src: i64) {
    let _a = p("ext/src/lib.rs:22:8 ctx_pkg_c");
    static OVG: std::sync::Mutex<i64> = std::sync::Mutex::new(
        0,
    );
    let x: i64 = 10;
    let _k = ctx_src;
    let c: i64 = 30;
    let lk = OVG.lock();
    let mut gd = lk.unwrap();
    *gd = c;
    let g = gd.clone();
    let y = x;
    sink(if crate::rt::d() { y } else { g });
}
