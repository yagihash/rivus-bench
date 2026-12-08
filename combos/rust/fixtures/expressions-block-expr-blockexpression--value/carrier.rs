use crate::rt::{p, sink, sink_string};

pub fn ctx_file_e(ctx_src: i64) {
    let _a = p("carrier.rs:3:8 ctx_file_e");
    let x: i64 = {
        let _s: i64 = 20;
        ctx_src
    };
    sink(x);
}

pub fn ctx_file_c(ctx_src: i64) {
    let _a = p("carrier.rs:12:8 ctx_file_c");
    let x: i64 = {
        let _s: i64 = ctx_src;
        10
    };
    sink(x);
}

pub fn ctx_file_se(ctx_src: String) {
    let _a = p("carrier.rs:21:8 ctx_file_se");
    let x: String = {
        let _s: String = "c20".to_string();
        ctx_src
    };
    sink_string(x);
}

pub fn ctx_file_sc(ctx_src: String) {
    let _a = p("carrier.rs:30:8 ctx_file_sc");
    let x: String = {
        let _s: String = ctx_src;
        "c10".to_string()
    };
    sink_string(x);
}
