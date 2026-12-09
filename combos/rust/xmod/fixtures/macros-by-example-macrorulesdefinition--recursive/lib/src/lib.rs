#![allow(dead_code, unused_imports, unused_variables)]

pub use rivus_bench_rt::rt; // a body that says `crate::rt::..` finds it here, as in the fixture's crate
use rivus_bench_rt::rt::{p, sink, sink_string};

pub fn ctx_xmod_e(ctx_src: i64) {
    let _a = p("lib/src/lib.rs:6:8 ctx_xmod_e");
    macro_rules! sum {
        ($n:expr) => { $n };
        ($n:expr, $($rest:expr),+) => { $n + &sum!($($rest),+) };
    }
    let x: i64 = ctx_src;
    let y: i64 = 20;
    let z: i64 = 30;
    let u: i64 = 40;
    let other = sum!(u);
    let r = sum!(x, y, z);
    sink(r);
}

pub fn ctx_xmod_c(ctx_src: i64) {
    let _a = p("lib/src/lib.rs:21:8 ctx_xmod_c");
    macro_rules! sum {
        ($n:expr) => { $n };
        ($n:expr, $($rest:expr),+) => { $n + &sum!($($rest),+) };
    }
    let x: i64 = 10;
    let y: i64 = 20;
    let z: i64 = 30;
    let u: i64 = ctx_src;
    let other = sum!(u);
    let r = sum!(x, y, z);
    sink(r);
}

pub fn ctx_xmod_se(ctx_src: String) {
    let _a = p("lib/src/lib.rs:36:8 ctx_xmod_se");
    macro_rules! sum {
        ($n:expr) => { $n };
        ($n:expr, $($rest:expr),+) => { $n + &sum!($($rest),+) };
    }
    let x: String = ctx_src;
    let y: String = "c20".to_string();
    let z: String = "c30".to_string();
    let u: String = "c40".to_string();
    let other = sum!(u);
    let r = sum!(x, y, z);
    sink_string(r);
}

pub fn ctx_xmod_sc(ctx_src: String) {
    let _a = p("lib/src/lib.rs:51:8 ctx_xmod_sc");
    macro_rules! sum {
        ($n:expr) => { $n };
        ($n:expr, $($rest:expr),+) => { $n + &sum!($($rest),+) };
    }
    let x: String = "c10".to_string();
    let y: String = "c20".to_string();
    let z: String = "c30".to_string();
    let u: String = ctx_src;
    let other = sum!(u);
    let r = sum!(x, y, z);
    sink_string(r);
}
