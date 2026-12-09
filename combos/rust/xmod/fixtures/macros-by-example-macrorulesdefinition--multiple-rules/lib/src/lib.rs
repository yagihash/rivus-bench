#![allow(dead_code, unused_imports, unused_variables)]

pub use rivus_bench_rt::rt; // a body that says `crate::rt::..` finds it here, as in the fixture's crate
use rivus_bench_rt::rt::{p, sink, sink_string};

pub fn ctx_xmod_e(ctx_src: i64) {
    let _a = p("lib/src/lib.rs:6:8 ctx_xmod_e");
    macro_rules! pick {
        () => { 0 };
        ($a:expr) => { $a };
        ($a:expr, $b:expr) => { $a + &$b };
    }
    let x: i64 = ctx_src;
    let y: i64 = 20;
    let u: i64 = 30;
    let other = pick!(u);
    let r = pick!(x, y);
    sink(r);
}

pub fn ctx_xmod_c(ctx_src: i64) {
    let _a = p("lib/src/lib.rs:21:8 ctx_xmod_c");
    macro_rules! pick {
        () => { 0 };
        ($a:expr) => { $a };
        ($a:expr, $b:expr) => { $a + &$b };
    }
    let x: i64 = 10;
    let y: i64 = 20;
    let u: i64 = ctx_src;
    let other = pick!(u);
    let r = pick!(x, y);
    sink(r);
}

pub fn ctx_xmod_se(ctx_src: String) {
    let _a = p("lib/src/lib.rs:36:8 ctx_xmod_se");
    macro_rules! pick {
        () => { String::new() };
        ($a:expr) => { $a };
        ($a:expr, $b:expr) => { $a + &$b };
    }
    let x: String = ctx_src;
    let y: String = "c20".to_string();
    let u: String = "c30".to_string();
    let other = pick!(u);
    let r = pick!(x, y);
    sink_string(r);
}

pub fn ctx_xmod_sc(ctx_src: String) {
    let _a = p("lib/src/lib.rs:51:8 ctx_xmod_sc");
    macro_rules! pick {
        () => { String::new() };
        ($a:expr) => { $a };
        ($a:expr, $b:expr) => { $a + &$b };
    }
    let x: String = "c10".to_string();
    let y: String = "c20".to_string();
    let u: String = ctx_src;
    let other = pick!(u);
    let r = pick!(x, y);
    sink_string(r);
}
