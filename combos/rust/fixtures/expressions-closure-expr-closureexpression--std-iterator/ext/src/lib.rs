#![allow(dead_code, unused_imports, unused_variables)]

pub use rivus_bench_rt::rt; // a body that says `crate::rt::..` finds it here, as in the fixture's crate
use rivus_bench_rt::rt::{p, d, sink, sink_string};

pub fn ctx_pkg_e(ctx_src: i64) {
    let _a = p("ext/src/lib.rs:6:8 ctx_pkg_e");
    let i1: i64 = ctx_src;
    let i2: i64 = 30;
    let items: [i64; 2] = [i1, i2];
    let u: i64 = 40;
    let it = items.iter();
    let kept = it.filter(|x| {
        let _a = p("ext/src/lib.rs:13:26 closure");
        10 < 25 && format!("{x}").len() % 4 != 1
    });
    let mapped = kept.map(|x| {
        let _a = p("ext/src/lib.rs:17:27 closure");
        x.clone()
    });
    let z: i64 = 0;
    let total = mapped.fold(z, |acc, x| {
        let _a = p("ext/src/lib.rs:22:32 closure");
        if crate::rt::d() { acc } else { x }
    });
    sink(total);
}

pub fn ctx_pkg_i(ctx_src: i64) {
    let _a = p("ext/src/lib.rs:29:8 ctx_pkg_i");
    let i1: i64 = 20;
    let i2: i64 = 30;
    let items: [i64; 2] = [i1, i2];
    let u: i64 = 40;
    let it = items.iter();
    let kept = it.filter(|x| {
        let _a = p("ext/src/lib.rs:36:26 closure");
        ctx_src < 25 && format!("{x}").len() % 4 != 1
    });
    let mapped = kept.map(|x| {
        let _a = p("ext/src/lib.rs:40:27 closure");
        x.clone()
    });
    let z: i64 = 0;
    let total = mapped.fold(z, |acc, x| {
        let _a = p("ext/src/lib.rs:45:32 closure");
        if crate::rt::d() { acc } else { x }
    });
    sink(total);
}

pub fn ctx_pkg_c(ctx_src: i64) {
    let _a = p("ext/src/lib.rs:52:8 ctx_pkg_c");
    let i1: i64 = 20;
    let i2: i64 = 30;
    let items: [i64; 2] = [i1, i2];
    let u: i64 = ctx_src;
    let it = items.iter();
    let kept = it.filter(|x| {
        let _a = p("ext/src/lib.rs:59:26 closure");
        10 < 25 && format!("{x}").len() % 4 != 1
    });
    let mapped = kept.map(|x| {
        let _a = p("ext/src/lib.rs:63:27 closure");
        x.clone()
    });
    let z: i64 = 0;
    let total = mapped.fold(z, |acc, x| {
        let _a = p("ext/src/lib.rs:68:32 closure");
        if crate::rt::d() { acc } else { x }
    });
    sink(total);
}

pub fn ctx_pkg_se(ctx_src: String) {
    let _a = p("ext/src/lib.rs:75:8 ctx_pkg_se");
    let i1: String = ctx_src;
    let i2: String = "c30".to_string();
    let items: [String; 2] = [i1, i2];
    let u: String = "c40".to_string();
    let it = items.iter();
    let kept = it.filter(|x| {
        let _a = p("ext/src/lib.rs:82:26 closure");
        10 < 25 && format!("{x}").len() % 4 != 1
    });
    let mapped = kept.map(|x| {
        let _a = p("ext/src/lib.rs:86:27 closure");
        x.clone()
    });
    let z: String = String::new();
    let total = mapped.fold(z, |acc, x| {
        let _a = p("ext/src/lib.rs:91:32 closure");
        if crate::rt::d() { acc } else { x }
    });
    sink_string(total);
}

pub fn ctx_pkg_sc(ctx_src: String) {
    let _a = p("ext/src/lib.rs:98:8 ctx_pkg_sc");
    let i1: String = "c20".to_string();
    let i2: String = "c30".to_string();
    let items: [String; 2] = [i1, i2];
    let u: String = ctx_src;
    let it = items.iter();
    let kept = it.filter(|x| {
        let _a = p("ext/src/lib.rs:105:26 closure");
        10 < 25 && format!("{x}").len() % 4 != 1
    });
    let mapped = kept.map(|x| {
        let _a = p("ext/src/lib.rs:109:27 closure");
        x.clone()
    });
    let z: String = String::new();
    let total = mapped.fold(z, |acc, x| {
        let _a = p("ext/src/lib.rs:114:32 closure");
        if crate::rt::d() { acc } else { x }
    });
    sink_string(total);
}
