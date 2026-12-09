#![allow(dead_code, unused_imports, unused_variables)]

pub use rivus_bench_rt::rt; // a body that says `crate::rt::..` finds it here, as in the fixture's crate
use rivus_bench_rt::rt::{p, sink, sink_string};

pub fn ctx_xmod_e(ctx_src: i64) {
    let _a = p("lib/src/lib.rs:6:8 ctx_xmod_e");
    let n: i64 = cfg_select! {
        false => 10,
        true => ctx_src,
        _ => 0,
    };
    sink(n);
}

pub fn ctx_xmod_c(ctx_src: i64) {
    let _a = p("lib/src/lib.rs:16:8 ctx_xmod_c");
    let n: i64 = cfg_select! {
        false => ctx_src,
        true => 20,
        _ => 0,
    };
    sink(n);
}

pub fn ctx_xmod_se(ctx_src: String) {
    let _a = p("lib/src/lib.rs:26:8 ctx_xmod_se");
    let n: String = cfg_select! {
        false => "c10".to_string(),
        true => ctx_src,
        _ => String::new(),
    };
    sink_string(n);
}

pub fn ctx_xmod_sc(ctx_src: String) {
    let _a = p("lib/src/lib.rs:36:8 ctx_xmod_sc");
    let n: String = cfg_select! {
        false => ctx_src,
        true => "c20".to_string(),
        _ => String::new(),
    };
    sink_string(n);
}
