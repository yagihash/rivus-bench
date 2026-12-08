use crate::rt::{p, d, sink, sink_string};

pub fn ctx_file_e(ctx_src: i64) {
    let _a = p("carrier.rs:3:8 ctx_file_e");
    struct OvS<T> {
        f: T,
        g: T,
    }
    let a: i64 = 10;
    let b: i64 = 20;
    let c: i64 = ctx_src;
    let base = OvS { f: a, g: b };
    let s = OvS { f: c, ..base };
    sink(if crate::rt::d() { s.f } else { s.g });
}

pub fn ctx_file_c(ctx_src: i64) {
    let _a = p("carrier.rs:17:8 ctx_file_c");
    struct OvS<T> {
        f: T,
        g: T,
    }
    let a: i64 = ctx_src;
    let b: i64 = 20;
    let c: i64 = 30;
    let base = OvS { f: a, g: b };
    let s = OvS { f: c, ..base };
    sink(if crate::rt::d() { s.f } else { s.g });
}

pub fn ctx_file_se(ctx_src: String) {
    let _a = p("carrier.rs:31:8 ctx_file_se");
    struct OvS<T> {
        f: T,
        g: T,
    }
    let a: String = "c10".to_string();
    let b: String = "c20".to_string();
    let c: String = ctx_src;
    let base = OvS { f: a, g: b };
    let s = OvS { f: c, ..base };
    sink_string(if crate::rt::d() { s.f } else { s.g });
}

pub fn ctx_file_sc(ctx_src: String) {
    let _a = p("carrier.rs:45:8 ctx_file_sc");
    struct OvS<T> {
        f: T,
        g: T,
    }
    let a: String = ctx_src;
    let b: String = "c20".to_string();
    let c: String = "c30".to_string();
    let base = OvS { f: a, g: b };
    let s = OvS { f: c, ..base };
    sink_string(if crate::rt::d() { s.f } else { s.g });
}
