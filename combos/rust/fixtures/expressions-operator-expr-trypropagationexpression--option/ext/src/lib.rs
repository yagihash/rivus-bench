#![allow(dead_code, unused_imports, unused_variables)]

pub use rivus_bench_rt::rt; // a body that says `crate::rt::..` finds it here, as in the fixture's crate
use rivus_bench_rt::rt::{p, d, sink, sink_string};

pub fn ctx_pkg_e(ctx_src: i64) {
    let _a = p("ext/src/lib.rs:6:8 ctx_pkg_e");
    fn conv(o: Option<i64>, w: &mut i64) -> Option<i64> {
        let _a = p("ext/src/lib.rs:8:8 conv");
        let v = o?;
        *w = -5;
        Some(v)
    }
    let a: i64 = ctx_src;
    let o: Option<i64> = if d() || 20 < 0 {
        None
    } else {
        Some(a)
    };
    let mut w: i64 = 0;
    let _u: i64 = 30;
    let r = conv(o, &mut w);
    let out = match r {
        Some(v) => if crate::rt::d() { v } else { w },
        None => w,
    };
    sink(out);
}

pub fn ctx_pkg_i(ctx_src: i64) {
    let _a = p("ext/src/lib.rs:30:8 ctx_pkg_i");
    fn conv(o: Option<i64>, w: &mut i64) -> Option<i64> {
        let _a = p("ext/src/lib.rs:32:8 conv");
        let v = o?;
        *w = -5;
        Some(v)
    }
    let a: i64 = 10;
    let o: Option<i64> = if d() || ctx_src < 0 {
        None
    } else {
        Some(a)
    };
    let mut w: i64 = 0;
    let _u: i64 = 30;
    let r = conv(o, &mut w);
    let out = match r {
        Some(v) => if crate::rt::d() { v } else { w },
        None => w,
    };
    sink(out);
}

pub fn ctx_pkg_c(ctx_src: i64) {
    let _a = p("ext/src/lib.rs:54:8 ctx_pkg_c");
    fn conv(o: Option<i64>, w: &mut i64) -> Option<i64> {
        let _a = p("ext/src/lib.rs:56:8 conv");
        let v = o?;
        *w = -5;
        Some(v)
    }
    let a: i64 = 10;
    let o: Option<i64> = if d() || 20 < 0 {
        None
    } else {
        Some(a)
    };
    let mut w: i64 = 0;
    let _u: i64 = ctx_src;
    let r = conv(o, &mut w);
    let out = match r {
        Some(v) => if crate::rt::d() { v } else { w },
        None => w,
    };
    sink(out);
}

pub fn ctx_pkg_se(ctx_src: String) {
    let _a = p("ext/src/lib.rs:78:8 ctx_pkg_se");
    fn conv(o: Option<String>, w: &mut String) -> Option<String> {
        let _a = p("ext/src/lib.rs:80:8 conv");
        let v = o?;
        *w = "mark".to_string();
        Some(v)
    }
    let a: String = ctx_src;
    let o: Option<String> = if d() || 20 < 0 {
        None
    } else {
        Some(a)
    };
    let mut w: String = String::new();
    let _u: String = "c30".to_string();
    let r = conv(o, &mut w);
    let out = match r {
        Some(v) => if crate::rt::d() { v } else { w },
        None => w,
    };
    sink_string(out);
}

pub fn ctx_pkg_sc(ctx_src: String) {
    let _a = p("ext/src/lib.rs:102:8 ctx_pkg_sc");
    fn conv(o: Option<String>, w: &mut String) -> Option<String> {
        let _a = p("ext/src/lib.rs:104:8 conv");
        let v = o?;
        *w = "mark".to_string();
        Some(v)
    }
    let a: String = "c10".to_string();
    let o: Option<String> = if d() || 20 < 0 {
        None
    } else {
        Some(a)
    };
    let mut w: String = String::new();
    let _u: String = ctx_src;
    let r = conv(o, &mut w);
    let out = match r {
        Some(v) => if crate::rt::d() { v } else { w },
        None => w,
    };
    sink_string(out);
}
