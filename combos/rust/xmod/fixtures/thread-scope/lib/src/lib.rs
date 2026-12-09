#![allow(dead_code, unused_imports, unused_variables)]

pub use rivus_bench_rt::rt; // a body that says `crate::rt::..` finds it here, as in the fixture's crate
use rivus_bench_rt::rt::{p, sink, sink_string};

pub fn ctx_xmod_e(ctx_src: i64) {
    let _a = p("lib/src/lib.rs:6:8 ctx_xmod_e");
    let x: i64 = ctx_src;
    let y: i64 = 20;
    let mut out: i64 = 0;
    std::thread::scope(|s| {
        let _a = p("lib/src/lib.rs:11:25 closure");
        let h = s.spawn(move || {
            let _a = p("lib/src/lib.rs:13:25 inner");
            x.clone()
        });
        let r = h.join();
        out = r.unwrap();
    });
    sink(out);
}

pub fn ctx_xmod_c(ctx_src: i64) {
    let _a = p("lib/src/lib.rs:23:8 ctx_xmod_c");
    let x: i64 = 10;
    let y: i64 = ctx_src;
    let mut out: i64 = 0;
    std::thread::scope(|s| {
        let _a = p("lib/src/lib.rs:28:25 closure");
        let h = s.spawn(move || {
            let _a = p("lib/src/lib.rs:30:25 inner");
            x.clone()
        });
        let r = h.join();
        out = r.unwrap();
    });
    sink(out);
}

pub fn ctx_xmod_se(ctx_src: String) {
    let _a = p("lib/src/lib.rs:40:8 ctx_xmod_se");
    let x: String = ctx_src;
    let y: String = "c20".to_string();
    let mut out: String = String::new();
    std::thread::scope(|s| {
        let _a = p("lib/src/lib.rs:45:25 closure");
        let h = s.spawn(move || {
            let _a = p("lib/src/lib.rs:47:25 inner");
            x.clone()
        });
        let r = h.join();
        out = r.unwrap();
    });
    sink_string(out);
}

pub fn ctx_xmod_sc(ctx_src: String) {
    let _a = p("lib/src/lib.rs:57:8 ctx_xmod_sc");
    let x: String = "c10".to_string();
    let y: String = ctx_src;
    let mut out: String = String::new();
    std::thread::scope(|s| {
        let _a = p("lib/src/lib.rs:62:25 closure");
        let h = s.spawn(move || {
            let _a = p("lib/src/lib.rs:64:25 inner");
            x.clone()
        });
        let r = h.join();
        out = r.unwrap();
    });
    sink_string(out);
}
