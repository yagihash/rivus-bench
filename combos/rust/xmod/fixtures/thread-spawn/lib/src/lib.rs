#![allow(dead_code, unused_imports, unused_variables)]

pub use rivus_bench_rt::rt; // a body that says `crate::rt::..` finds it here, as in the fixture's crate
use rivus_bench_rt::rt::{p, sink, sink_string};

pub fn ctx_xmod_e(ctx_src: i64) {
    let _a = p("lib/src/lib.rs:6:8 ctx_xmod_e");
    let x: i64 = ctx_src;
    let y: i64 = 20;
    let h = std::thread::spawn(move || {
        let _a = p("lib/src/lib.rs:10:32 closure");
        x.clone()
    });
    let r = h.join();
    let v = r.unwrap();
    sink(v);
}

pub fn ctx_xmod_c(ctx_src: i64) {
    let _a = p("lib/src/lib.rs:19:8 ctx_xmod_c");
    let x: i64 = 10;
    let y: i64 = ctx_src;
    let h = std::thread::spawn(move || {
        let _a = p("lib/src/lib.rs:23:32 closure");
        x.clone()
    });
    let r = h.join();
    let v = r.unwrap();
    sink(v);
}

pub fn ctx_xmod_se(ctx_src: String) {
    let _a = p("lib/src/lib.rs:32:8 ctx_xmod_se");
    let x: String = ctx_src;
    let y: String = "c20".to_string();
    let h = std::thread::spawn(move || {
        let _a = p("lib/src/lib.rs:36:32 closure");
        x.clone()
    });
    let r = h.join();
    let v = r.unwrap();
    sink_string(v);
}

pub fn ctx_xmod_sc(ctx_src: String) {
    let _a = p("lib/src/lib.rs:45:8 ctx_xmod_sc");
    let x: String = "c10".to_string();
    let y: String = ctx_src;
    let h = std::thread::spawn(move || {
        let _a = p("lib/src/lib.rs:49:32 closure");
        x.clone()
    });
    let r = h.join();
    let v = r.unwrap();
    sink_string(v);
}
