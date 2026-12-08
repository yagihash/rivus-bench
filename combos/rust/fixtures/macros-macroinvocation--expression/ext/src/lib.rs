#![allow(dead_code, unused_imports, unused_variables)]

pub use rivus_bench_rt::rt; // a body that says `crate::rt::..` finds it here, as in the fixture's crate
use rivus_bench_rt::rt::{p, sink, sink_string};

pub fn ctx_pkg_e(ctx_src: i64) {
    let _a = p("ext/src/lib.rs:6:8 ctx_pkg_e");
    macro_rules! add {
        ($a:expr, $b:expr, $skip:expr) => { $a + &$b };
    }
    let x: i64 = ctx_src;
    let y: i64 = 20;
    let u: i64 = 30;
    let r = add!(x, y, u);
    sink(r);
}

pub fn ctx_pkg_c(ctx_src: i64) {
    let _a = p("ext/src/lib.rs:18:8 ctx_pkg_c");
    macro_rules! add {
        ($a:expr, $b:expr, $skip:expr) => { $a + &$b };
    }
    let x: i64 = 10;
    let y: i64 = 20;
    let u: i64 = ctx_src;
    let r = add!(x, y, u);
    sink(r);
}

pub fn ctx_pkg_se(ctx_src: String) {
    let _a = p("ext/src/lib.rs:30:8 ctx_pkg_se");
    macro_rules! add {
        ($a:expr, $b:expr, $skip:expr) => { $a + &$b };
    }
    let x: String = ctx_src;
    let y: String = "c20".to_string();
    let u: String = "c30".to_string();
    let r = add!(x, y, u);
    sink_string(r);
}

pub fn ctx_pkg_sc(ctx_src: String) {
    let _a = p("ext/src/lib.rs:42:8 ctx_pkg_sc");
    macro_rules! add {
        ($a:expr, $b:expr, $skip:expr) => { $a + &$b };
    }
    let x: String = "c10".to_string();
    let y: String = "c20".to_string();
    let u: String = ctx_src;
    let r = add!(x, y, u);
    sink_string(r);
}
