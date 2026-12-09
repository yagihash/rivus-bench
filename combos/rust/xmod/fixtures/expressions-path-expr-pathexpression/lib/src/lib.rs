#![allow(dead_code, unused_imports, unused_variables)]

pub use rivus_bench_rt::rt; // a body that says `crate::rt::..` finds it here, as in the fixture's crate
use rivus_bench_rt::rt::{p, d, sink, sink_string};

pub fn ctx_xmod_e(ctx_src: i64) {
    let _a = p("lib/src/lib.rs:6:8 ctx_xmod_e");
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

pub fn ctx_xmod_c(ctx_src: i64) {
    let _a = p("lib/src/lib.rs:22:8 ctx_xmod_c");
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

pub fn ctx_xmod_se(ctx_src: String) {
    let _a = p("lib/src/lib.rs:38:8 ctx_xmod_se");
    static OVG: std::sync::Mutex<String> = std::sync::Mutex::new(
        String::new(),
    );
    let x: String = ctx_src;
    let _k = "c20".to_string();
    let c: String = "c30".to_string();
    let lk = OVG.lock();
    let mut gd = lk.unwrap();
    *gd = c;
    let g = gd.clone();
    let y = x;
    sink_string(if crate::rt::d() { y } else { g });
}

pub fn ctx_xmod_sc(ctx_src: String) {
    let _a = p("lib/src/lib.rs:54:8 ctx_xmod_sc");
    static OVG: std::sync::Mutex<String> = std::sync::Mutex::new(
        String::new(),
    );
    let x: String = "c10".to_string();
    let _k = ctx_src;
    let c: String = "c30".to_string();
    let lk = OVG.lock();
    let mut gd = lk.unwrap();
    *gd = c;
    let g = gd.clone();
    let y = x;
    sink_string(if crate::rt::d() { y } else { g });
}
