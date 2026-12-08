use crate::rt::{p, d, sink, sink_string};

pub fn ctx_file_e(ctx_src: i64) {
    let _a = p("carrier.rs:3:8 ctx_file_e");
    let g: i64 = if d() {
        30
    } else {
        -5
    };
    let x: i64 = match 5 {
        _ if g >= 0 => ctx_src,
        _ => 20,
    };
    let _u: i64 = 40;
    sink(x);
}

pub fn ctx_file_i(ctx_src: i64) {
    let _a = p("carrier.rs:18:8 ctx_file_i");
    let g: i64 = if d() {
        ctx_src
    } else {
        -5
    };
    let x: i64 = match 5 {
        _ if g >= 0 => 10,
        _ => 20,
    };
    let _u: i64 = 40;
    sink(x);
}

pub fn ctx_file_c(ctx_src: i64) {
    let _a = p("carrier.rs:33:8 ctx_file_c");
    let g: i64 = if d() {
        30
    } else {
        -5
    };
    let x: i64 = match 5 {
        _ if g >= 0 => 10,
        _ => 20,
    };
    let _u: i64 = ctx_src;
    sink(x);
}

pub fn ctx_file_se(ctx_src: String) {
    let _a = p("carrier.rs:48:8 ctx_file_se");
    let g: i64 = if d() {
        30
    } else {
        -5
    };
    let x: String = match 5 {
        _ if g >= 0 => ctx_src,
        _ => "c20".to_string(),
    };
    let _u: String = "c40".to_string();
    sink_string(x);
}

pub fn ctx_file_sc(ctx_src: String) {
    let _a = p("carrier.rs:63:8 ctx_file_sc");
    let g: i64 = if d() {
        30
    } else {
        -5
    };
    let x: String = match 5 {
        _ if g >= 0 => "c10".to_string(),
        _ => "c20".to_string(),
    };
    let _u: String = ctx_src;
    sink_string(x);
}
