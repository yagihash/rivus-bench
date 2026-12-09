#![allow(dead_code, unused_imports, unused_variables)]

pub use rivus_bench_rt::rt; // a body that says `crate::rt::..` finds it here, as in the fixture's crate
use rivus_bench_rt::rt::{p, sink, sink_string};

pub fn ctx_xmod_e(ctx_src: i64) {
    let _a = p("lib/src/lib.rs:6:8 ctx_xmod_e");
    macro_rules! tail {
        ($first:expr $(, $rest:expr)+) => { 0 $( + &$rest )+ };
    }
    let x: i64 = 10;
    let y: i64 = ctx_src;
    let z: i64 = 30;
    let r = tail!(x, y, z);
    sink(r);
}

pub fn ctx_xmod_c(ctx_src: i64) {
    let _a = p("lib/src/lib.rs:18:8 ctx_xmod_c");
    macro_rules! tail {
        ($first:expr $(, $rest:expr)+) => { 0 $( + &$rest )+ };
    }
    let x: i64 = ctx_src;
    let y: i64 = 20;
    let z: i64 = 30;
    let r = tail!(x, y, z);
    sink(r);
}

pub fn ctx_xmod_se(ctx_src: String) {
    let _a = p("lib/src/lib.rs:30:8 ctx_xmod_se");
    macro_rules! tail {
        ($first:expr $(, $rest:expr)+) => { String::new() $( + &$rest )+ };
    }
    let x: String = "c10".to_string();
    let y: String = ctx_src;
    let z: String = "c30".to_string();
    let r = tail!(x, y, z);
    sink_string(r);
}

pub fn ctx_xmod_sc(ctx_src: String) {
    let _a = p("lib/src/lib.rs:42:8 ctx_xmod_sc");
    macro_rules! tail {
        ($first:expr $(, $rest:expr)+) => { String::new() $( + &$rest )+ };
    }
    let x: String = ctx_src;
    let y: String = "c20".to_string();
    let z: String = "c30".to_string();
    let r = tail!(x, y, z);
    sink_string(r);
}
