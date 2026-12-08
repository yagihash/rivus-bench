use crate::rt::{p, sink, sink_string};

pub fn ctx_file_e(ctx_src: i64) {
    let _a = p("carrier.rs:3:8 ctx_file_e");
    let _k = 20;
    let x: i64 = ctx_src;
    let a = [&x; 3];
    let r = a[2].clone();
    sink(r);
}

pub fn ctx_file_c(ctx_src: i64) {
    let _a = p("carrier.rs:12:8 ctx_file_c");
    let _k = ctx_src;
    let x: i64 = 10;
    let a = [&x; 3];
    let r = a[2].clone();
    sink(r);
}

pub fn ctx_file_se(ctx_src: String) {
    let _a = p("carrier.rs:21:8 ctx_file_se");
    let _k = "c20".to_string();
    let x: String = ctx_src;
    let a = [&x; 3];
    let r = a[2].clone();
    sink_string(r);
}

pub fn ctx_file_sc(ctx_src: String) {
    let _a = p("carrier.rs:30:8 ctx_file_sc");
    let _k = ctx_src;
    let x: String = "c10".to_string();
    let a = [&x; 3];
    let r = a[2].clone();
    sink_string(r);
}
