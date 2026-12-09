#![allow(dead_code, unused_imports, unused_variables)]

pub use rivus_bench_rt::rt; // a body that says `crate::rt::..` finds it here, as in the fixture's crate
use rivus_bench_rt::rt::{p, sink, sink_string};

fn flow_part_first_xmod_cat((a, b): (i64, i64)) -> i64 { a + &b }

pub fn ctx_xmod_e(ctx_src: i64) {
    let _a = p("lib/src/lib.rs:8:8 ctx_xmod_e");
    let a: i64 = ctx_src;
    let b: i64 = 20;
    let u: i64 = 30;
    let r = flow_part_first_xmod_cat((a, b));
    sink(r);
}

fn ctrl_1_xmod_cat((a, b): (i64, i64)) -> i64 { a + &b }

pub fn ctx_xmod_c(ctx_src: i64) {
    let _a = p("lib/src/lib.rs:19:8 ctx_xmod_c");
    let a: i64 = 10;
    let b: i64 = 20;
    let u: i64 = ctx_src;
    let r = ctrl_1_xmod_cat((a, b));
    sink(r);
}

fn flow_part_first_string_xmod_cat((a, b): (String, String)) -> String { a + &b }

pub fn ctx_xmod_se(ctx_src: String) {
    let _a = p("lib/src/lib.rs:30:8 ctx_xmod_se");
    let a: String = ctx_src;
    let b: String = "c20".to_string();
    let u: String = "c30".to_string();
    let r = flow_part_first_string_xmod_cat((a, b));
    sink_string(r);
}

fn ctrl_2_xmod_cat((a, b): (String, String)) -> String { a + &b }

pub fn ctx_xmod_sc(ctx_src: String) {
    let _a = p("lib/src/lib.rs:41:8 ctx_xmod_sc");
    let a: String = "c10".to_string();
    let b: String = "c20".to_string();
    let u: String = ctx_src;
    let r = ctrl_2_xmod_cat((a, b));
    sink_string(r);
}
