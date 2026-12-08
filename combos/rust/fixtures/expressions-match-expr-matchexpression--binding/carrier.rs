use crate::rt::{p, d, sink, sink_string};

pub fn ctx_file_e(ctx_src: i64) {
    let _a = p("carrier.rs:3:8 ctx_file_e");
    let c: i64 = ctx_src;
    let k: bool = d();
    let x: i64 = match (c, k) {
        n @ (_, true) => n.0,
        _ => 10,
    };
    let _u: i64 = 30;
    sink(x);
}

pub fn ctx_file_c(ctx_src: i64) {
    let _a = p("carrier.rs:15:8 ctx_file_c");
    let c: i64 = 20;
    let k: bool = d();
    let x: i64 = match (c, k) {
        n @ (_, true) => n.0,
        _ => 10,
    };
    let _u: i64 = ctx_src;
    sink(x);
}

pub fn ctx_file_se(ctx_src: String) {
    let _a = p("carrier.rs:27:8 ctx_file_se");
    let c: String = ctx_src;
    let k: bool = d();
    let x: String = match (c, k) {
        n @ (_, true) => n.0,
        _ => "c10".to_string(),
    };
    let _u: String = "c30".to_string();
    sink_string(x);
}

pub fn ctx_file_sc(ctx_src: String) {
    let _a = p("carrier.rs:39:8 ctx_file_sc");
    let c: String = "c20".to_string();
    let k: bool = d();
    let x: String = match (c, k) {
        n @ (_, true) => n.0,
        _ => "c10".to_string(),
    };
    let _u: String = ctx_src;
    sink_string(x);
}
