use crate::rt::{p, d, sink, sink_string};

pub fn ctx_file_e(ctx_src: i64) {
    let _a = p("carrier.rs:3:8 ctx_file_e");
    struct OvS<T> {
        f: T,
        g: T,
    }
    let a = ctx_src;
    let b = 20;
    let mut s = OvS { f: a, g: b };
    s.g = 30;
    let f = s.f.clone();
    let g = s.g.clone();
    let r = if crate::rt::d() { f } else { g };
    sink(r);
}

pub fn ctx_file_c(ctx_src: i64) {
    let _a = p("carrier.rs:19:8 ctx_file_c");
    struct OvS<T> {
        f: T,
        g: T,
    }
    let a = 10;
    let b = ctx_src;
    let mut s = OvS { f: a, g: b };
    s.g = 30;
    let f = s.f.clone();
    let g = s.g.clone();
    let r = if crate::rt::d() { f } else { g };
    sink(r);
}

pub fn ctx_file_se(ctx_src: String) {
    let _a = p("carrier.rs:35:8 ctx_file_se");
    struct OvS<T> {
        f: T,
        g: T,
    }
    let a = ctx_src;
    let b = "c20".to_string();
    let mut s = OvS { f: a, g: b };
    s.g = "c30".to_string();
    let f = s.f.clone();
    let g = s.g.clone();
    let r = if crate::rt::d() { f } else { g };
    sink_string(r);
}

pub fn ctx_file_sc(ctx_src: String) {
    let _a = p("carrier.rs:51:8 ctx_file_sc");
    struct OvS<T> {
        f: T,
        g: T,
    }
    let a = "c10".to_string();
    let b = ctx_src;
    let mut s = OvS { f: a, g: b };
    s.g = "c30".to_string();
    let f = s.f.clone();
    let g = s.g.clone();
    let r = if crate::rt::d() { f } else { g };
    sink_string(r);
}
