use crate::rt::{p, sink, sink_string};

pub fn ctx_file_e(ctx_src: i64) {
    let _a = p("carrier.rs:3:8 ctx_file_e");
    let _k = 20;
    let b: i64 = ctx_src;
    let r = ..=b;
    sink(r.end);
}

pub fn ctx_file_c(ctx_src: i64) {
    let _a = p("carrier.rs:11:8 ctx_file_c");
    let _k = ctx_src;
    let b: i64 = 10;
    let r = ..=b;
    sink(r.end);
}

pub fn ctx_file_se(ctx_src: String) {
    let _a = p("carrier.rs:19:8 ctx_file_se");
    let _k = "c20".to_string();
    let b: String = ctx_src;
    let r = ..=b;
    sink_string(r.end);
}

pub fn ctx_file_sc(ctx_src: String) {
    let _a = p("carrier.rs:27:8 ctx_file_sc");
    let _k = ctx_src;
    let b: String = "c10".to_string();
    let r = ..=b;
    sink_string(r.end);
}
