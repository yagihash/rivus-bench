#![allow(dead_code, unused_imports, unused_variables)]

pub use rivus_bench_rt::rt; // a body that says `crate::rt::..` finds it here, as in the fixture's crate
use rivus_bench_rt::rt::{p, sink};

pub fn ctx_pkg_e(ctx_src: i64) {
    let _a = p("ext/src/lib.rs:6:8 ctx_pkg_e");
    let x: i64 = ctx_src;
    let y: i64 = 20;
    let mut out: i64 = 0;
    std::thread::scope(|s| {
        let _a = p("ext/src/lib.rs:11:25 closure");
        let h = s.spawn(move || {
            let _a = p("ext/src/lib.rs:13:25 inner");
            x.clone()
        });
        let r = h.join();
        out = r.unwrap();
    });
    sink(out);
}

pub fn ctx_pkg_c(ctx_src: i64) {
    let _a = p("ext/src/lib.rs:23:8 ctx_pkg_c");
    let x: i64 = 10;
    let y: i64 = ctx_src;
    let mut out: i64 = 0;
    std::thread::scope(|s| {
        let _a = p("ext/src/lib.rs:28:25 closure");
        let h = s.spawn(move || {
            let _a = p("ext/src/lib.rs:30:25 inner");
            x.clone()
        });
        let r = h.join();
        out = r.unwrap();
    });
    sink(out);
}
