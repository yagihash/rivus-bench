#![allow(dead_code, unused_imports, unused_variables)]

pub use rivus_bench_rt::rt; // a body that says `crate::rt::..` finds it here, as in the fixture's crate
use rivus_bench_rt::rt::{p, sink, sink_string};

pub fn ctx_xmod_e(ctx_src: i64) {
    let _a = p("lib/src/lib.rs:6:8 ctx_xmod_e");
    macro_rules! declare {
        ($skip:expr) => {
            fn alpha(n: i64) -> i64 {
                let _a = p("lib/src/lib.rs:10:16 alpha");
                n + &-5
            }
        };
    }
    let x: i64 = ctx_src;
    let y: i64 = 20;
    declare!(y);
    let r = alpha(x);
    sink(r);
}

pub fn ctx_xmod_c(ctx_src: i64) {
    let _a = p("lib/src/lib.rs:23:8 ctx_xmod_c");
    macro_rules! declare {
        ($skip:expr) => {
            fn alpha(n: i64) -> i64 {
                let _a = p("lib/src/lib.rs:27:16 alpha");
                n + &-5
            }
        };
    }
    let x: i64 = 10;
    let y: i64 = ctx_src;
    declare!(y);
    let r = alpha(x);
    sink(r);
}

pub fn ctx_xmod_se(ctx_src: String) {
    let _a = p("lib/src/lib.rs:40:8 ctx_xmod_se");
    macro_rules! declare {
        ($skip:expr) => {
            fn alpha(n: String) -> String {
                let _a = p("lib/src/lib.rs:44:16 alpha");
                n + &"mark".to_string()
            }
        };
    }
    let x: String = ctx_src;
    let y: String = "c20".to_string();
    declare!(y);
    let r = alpha(x);
    sink_string(r);
}

pub fn ctx_xmod_sc(ctx_src: String) {
    let _a = p("lib/src/lib.rs:57:8 ctx_xmod_sc");
    macro_rules! declare {
        ($skip:expr) => {
            fn alpha(n: String) -> String {
                let _a = p("lib/src/lib.rs:61:16 alpha");
                n + &"mark".to_string()
            }
        };
    }
    let x: String = "c10".to_string();
    let y: String = ctx_src;
    declare!(y);
    let r = alpha(x);
    sink_string(r);
}
