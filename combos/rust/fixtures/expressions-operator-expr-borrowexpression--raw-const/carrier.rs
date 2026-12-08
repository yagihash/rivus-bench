use crate::rt::{p, sink, sink_string};

pub fn ctx_file_e(ctx_src: i64) {
    let _a = p("carrier.rs:3:8 ctx_file_e");
    let x: i64 = ctx_src;
    let _k = 20;
    let p = &raw const x;
    let v = unsafe { (*p).clone() };
    sink(v);
}

pub fn ctx_file_c(ctx_src: i64) {
    let _a = p("carrier.rs:12:8 ctx_file_c");
    let x: i64 = 10;
    let _k = ctx_src;
    let p = &raw const x;
    let v = unsafe { (*p).clone() };
    sink(v);
}

pub fn ctx_file_se(ctx_src: String) {
    let _a = p("carrier.rs:21:8 ctx_file_se");
    let x: String = ctx_src;
    let _k = "c20".to_string();
    let p = &raw const x;
    let v = unsafe { (*p).clone() };
    sink_string(v);
}

pub fn ctx_file_sc(ctx_src: String) {
    let _a = p("carrier.rs:30:8 ctx_file_sc");
    let x: String = "c10".to_string();
    let _k = ctx_src;
    let p = &raw const x;
    let v = unsafe { (*p).clone() };
    sink_string(v);
}
