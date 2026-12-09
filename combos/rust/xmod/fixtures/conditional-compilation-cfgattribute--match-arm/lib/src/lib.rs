#![allow(dead_code, unused_imports, unused_variables)]

pub use rivus_bench_rt::rt; // a body that says `crate::rt::..` finds it here, as in the fixture's crate
use rivus_bench_rt::rt::{p, sink, sink_string};

pub fn ctx_xmod_e(ctx_src: i64) {
    let _a = p("lib/src/lib.rs:6:8 ctx_xmod_e");
    let n: i64 = 1;
    let r: i64 = match n {
        #[cfg(any())]
        1 => 10,
        #[cfg(all())]
        1 => ctx_src,
        _ => 0,
    };
    sink(r);
}

pub fn ctx_xmod_c(ctx_src: i64) {
    let _a = p("lib/src/lib.rs:19:8 ctx_xmod_c");
    let n: i64 = 1;
    let r: i64 = match n {
        #[cfg(any())]
        1 => ctx_src,
        #[cfg(all())]
        1 => 20,
        _ => 0,
    };
    sink(r);
}

pub fn ctx_xmod_se(ctx_src: String) {
    let _a = p("lib/src/lib.rs:32:8 ctx_xmod_se");
    let n: i64 = 1;
    let r: String = match n {
        #[cfg(any())]
        1 => "c10".to_string(),
        #[cfg(all())]
        1 => ctx_src,
        _ => String::new(),
    };
    sink_string(r);
}

pub fn ctx_xmod_sc(ctx_src: String) {
    let _a = p("lib/src/lib.rs:45:8 ctx_xmod_sc");
    let n: i64 = 1;
    let r: String = match n {
        #[cfg(any())]
        1 => ctx_src,
        #[cfg(all())]
        1 => "c20".to_string(),
        _ => String::new(),
    };
    sink_string(r);
}
