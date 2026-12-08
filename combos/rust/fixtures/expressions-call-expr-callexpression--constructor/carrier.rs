use crate::rt::{p, sink, sink_string};

pub fn ctx_file_e(ctx_src: i64) {
    let _a = p("carrier.rs:3:8 ctx_file_e");
    struct OvT<T>(T, T);
    let a: i64 = ctx_src;
    let b: i64 = 20;
    let t = OvT(a, b);
    let r = t.0;
    sink(r);
}

pub fn ctx_file_c(ctx_src: i64) {
    let _a = p("carrier.rs:13:8 ctx_file_c");
    struct OvT<T>(T, T);
    let a: i64 = 10;
    let b: i64 = ctx_src;
    let t = OvT(a, b);
    let r = t.0;
    sink(r);
}

pub fn ctx_file_se(ctx_src: String) {
    let _a = p("carrier.rs:23:8 ctx_file_se");
    struct OvT<T>(T, T);
    let a: String = ctx_src;
    let b: String = "c20".to_string();
    let t = OvT(a, b);
    let r = t.0;
    sink_string(r);
}

pub fn ctx_file_sc(ctx_src: String) {
    let _a = p("carrier.rs:33:8 ctx_file_sc");
    struct OvT<T>(T, T);
    let a: String = "c10".to_string();
    let b: String = ctx_src;
    let t = OvT(a, b);
    let r = t.0;
    sink_string(r);
}
