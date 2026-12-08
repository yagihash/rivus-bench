use crate::rt::{p, d, sink, sink_string};

pub fn ctx_file_e(ctx_src: i64) {
    let _a = p("carrier.rs:3:8 ctx_file_e");
    let x: i64 = if d() || 30 < 0 {
        ctx_src
    } else {
        20
    };
    let _u: i64 = 40;
    sink(x);
}

pub fn ctx_file_i(ctx_src: i64) {
    let _a = p("carrier.rs:14:8 ctx_file_i");
    let x: i64 = if d() || ctx_src < 0 {
        10
    } else {
        20
    };
    let _u: i64 = 40;
    sink(x);
}

pub fn ctx_file_c(ctx_src: i64) {
    let _a = p("carrier.rs:25:8 ctx_file_c");
    let x: i64 = if d() || 30 < 0 {
        10
    } else {
        20
    };
    let _u: i64 = ctx_src;
    sink(x);
}

pub fn ctx_file_se(ctx_src: String) {
    let _a = p("carrier.rs:36:8 ctx_file_se");
    let x: String = if d() || 30 < 0 {
        ctx_src
    } else {
        "c20".to_string()
    };
    let _u: String = "c40".to_string();
    sink_string(x);
}

pub fn ctx_file_sc(ctx_src: String) {
    let _a = p("carrier.rs:47:8 ctx_file_sc");
    let x: String = if d() || 30 < 0 {
        "c10".to_string()
    } else {
        "c20".to_string()
    };
    let _u: String = ctx_src;
    sink_string(x);
}
