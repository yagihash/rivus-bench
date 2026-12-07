#![allow(dead_code, unused_imports, unused_variables)]

pub use rivus_bench_rt::rt; // a body that says `crate::rt::..` finds it here, as in the fixture's crate
use rivus_bench_rt::rt::{p, d, sink};

pub fn ctx_pkg_e(ctx_src: i64) {
    let _a = p("ext/src/lib.rs:6:8 ctx_pkg_e");
    let a: i64 = ctx_src;
    let u: i64 = 30;
    let o = if crate::rt::d() {
        Some(a)
    } else {
        None
    };
    let m = o.map(|x| {
        let _a = p("ext/src/lib.rs:15:19 closure");
        x
    });
    let r = m.unwrap_or_else(|| {
        let _a = p("ext/src/lib.rs:19:30 closure");
        20
    });
    sink(r);
}

pub fn ctx_pkg_c(ctx_src: i64) {
    let _a = p("ext/src/lib.rs:26:8 ctx_pkg_c");
    let a: i64 = 10;
    let u: i64 = ctx_src;
    let o = if crate::rt::d() {
        Some(a)
    } else {
        None
    };
    let m = o.map(|x| {
        let _a = p("ext/src/lib.rs:35:19 closure");
        x
    });
    let r = m.unwrap_or_else(|| {
        let _a = p("ext/src/lib.rs:39:30 closure");
        20
    });
    sink(r);
}
