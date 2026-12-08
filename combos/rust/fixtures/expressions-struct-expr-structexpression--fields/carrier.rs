use crate::rt::{p, d, sink, sink_string};

pub fn ctx_file_e(ctx_src: i64) {
    let _a = p("carrier.rs:3:8 ctx_file_e");
    struct OvS<T> {
        f: T,
        g: T,
    }
    let _k = 30;
    let a: i64 = ctx_src;
    let b: i64 = 20;
    let s = OvS { f: a, g: b };
    sink(if crate::rt::d() { s.f } else { s.g });
}

pub fn ctx_file_c(ctx_src: i64) {
    let _a = p("carrier.rs:16:8 ctx_file_c");
    struct OvS<T> {
        f: T,
        g: T,
    }
    let _k = ctx_src;
    let a: i64 = 10;
    let b: i64 = 20;
    let s = OvS { f: a, g: b };
    sink(if crate::rt::d() { s.f } else { s.g });
}

pub fn ctx_file_se(ctx_src: String) {
    let _a = p("carrier.rs:29:8 ctx_file_se");
    struct OvS<T> {
        f: T,
        g: T,
    }
    let _k = "c30".to_string();
    let a: String = ctx_src;
    let b: String = "c20".to_string();
    let s = OvS { f: a, g: b };
    sink_string(if crate::rt::d() { s.f } else { s.g });
}

pub fn ctx_file_sc(ctx_src: String) {
    let _a = p("carrier.rs:42:8 ctx_file_sc");
    struct OvS<T> {
        f: T,
        g: T,
    }
    let _k = ctx_src;
    let a: String = "c10".to_string();
    let b: String = "c20".to_string();
    let s = OvS { f: a, g: b };
    sink_string(if crate::rt::d() { s.f } else { s.g });
}
