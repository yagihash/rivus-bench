use crate::rt::{p, d, sink, sink_string};

pub fn ctx_file_e(ctx_src: i64) {
    let _a = p("carrier.rs:3:8 ctx_file_e");
    let mut x: i64 = 20;
    let _u: i64 = 40;
    if d() || 30 < 0 {
        x = ctx_src;
    }
    sink(x);
}

pub fn ctx_file_i(ctx_src: i64) {
    let _a = p("carrier.rs:13:8 ctx_file_i");
    let mut x: i64 = 20;
    let _u: i64 = 40;
    if d() || ctx_src < 0 {
        x = 10;
    }
    sink(x);
}

pub fn ctx_file_c(ctx_src: i64) {
    let _a = p("carrier.rs:23:8 ctx_file_c");
    let mut x: i64 = 20;
    let _u: i64 = ctx_src;
    if d() || 30 < 0 {
        x = 10;
    }
    sink(x);
}

pub fn ctx_file_se(ctx_src: String) {
    let _a = p("carrier.rs:33:8 ctx_file_se");
    let mut x: String = "c20".to_string();
    let _u: String = "c40".to_string();
    if d() || 30 < 0 {
        x = ctx_src;
    }
    sink_string(x);
}

pub fn ctx_file_sc(ctx_src: String) {
    let _a = p("carrier.rs:43:8 ctx_file_sc");
    let mut x: String = "c20".to_string();
    let _u: String = ctx_src;
    if d() || 30 < 0 {
        x = "c10".to_string();
    }
    sink_string(x);
}
