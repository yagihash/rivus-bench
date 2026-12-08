use crate::rt::{p, sink, sink_string};

pub fn ctx_file_e(ctx_src: i64) {
    let _a = p("carrier.rs:3:8 ctx_file_e");
    let mut x: i64 = 10;
    let w = x;
    x = ctx_src;
    sink(x);
}

pub fn ctx_file_c(ctx_src: i64) {
    let _a = p("carrier.rs:11:8 ctx_file_c");
    let mut x: i64 = ctx_src;
    let w = x;
    x = 20;
    sink(x);
}

pub fn ctx_file_se(ctx_src: String) {
    let _a = p("carrier.rs:19:8 ctx_file_se");
    let mut x: String = "c10".to_string();
    let w = x;
    x = ctx_src;
    sink_string(x);
}

pub fn ctx_file_sc(ctx_src: String) {
    let _a = p("carrier.rs:27:8 ctx_file_sc");
    let mut x: String = ctx_src;
    let w = x;
    x = "c20".to_string();
    sink_string(x);
}
