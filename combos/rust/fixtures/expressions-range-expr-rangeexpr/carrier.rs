use crate::rt::{p, d, sink, sink_string};

pub fn ctx_file_e(ctx_src: i64) {
    let _a = p("carrier.rs:3:8 ctx_file_e");
    let _k = 30;
    let a: i64 = ctx_src;
    let b: i64 = 20;
    let r = a..b;
    sink(if crate::rt::d() { r.start } else { r.end });
}

pub fn ctx_file_c(ctx_src: i64) {
    let _a = p("carrier.rs:12:8 ctx_file_c");
    let _k = ctx_src;
    let a: i64 = 10;
    let b: i64 = 20;
    let r = a..b;
    sink(if crate::rt::d() { r.start } else { r.end });
}

pub fn ctx_file_se(ctx_src: String) {
    let _a = p("carrier.rs:21:8 ctx_file_se");
    let _k = "c30".to_string();
    let a: String = ctx_src;
    let b: String = "c20".to_string();
    let r = a..b;
    sink_string(if crate::rt::d() { r.start } else { r.end });
}

pub fn ctx_file_sc(ctx_src: String) {
    let _a = p("carrier.rs:30:8 ctx_file_sc");
    let _k = ctx_src;
    let a: String = "c10".to_string();
    let b: String = "c20".to_string();
    let r = a..b;
    sink_string(if crate::rt::d() { r.start } else { r.end });
}
