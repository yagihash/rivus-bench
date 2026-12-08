use crate::rt::{p, sink, sink_string};

pub fn ctx_file_e(ctx_src: i64) {
    let _a = p("carrier.rs:3:8 ctx_file_e");
    #[derive(Clone)]
    struct FlP<T> { v: T }
    let a = FlP { v: ctx_src };
    let u: i64 = 20;
    let b = a.clone();
    sink(b.v);
}

pub fn ctx_file_c(ctx_src: i64) {
    let _a = p("carrier.rs:13:8 ctx_file_c");
    #[derive(Clone)]
    struct FlP<T> { v: T }
    let a = FlP { v: 10 };
    let u: i64 = ctx_src;
    let b = a.clone();
    sink(b.v);
}

pub fn ctx_file_se(ctx_src: String) {
    let _a = p("carrier.rs:23:8 ctx_file_se");
    #[derive(Clone)]
    struct FlP<T> { v: T }
    let a = FlP { v: ctx_src };
    let u: String = "c20".to_string();
    let b = a.clone();
    sink_string(b.v);
}

pub fn ctx_file_sc(ctx_src: String) {
    let _a = p("carrier.rs:33:8 ctx_file_sc");
    #[derive(Clone)]
    struct FlP<T> { v: T }
    let a = FlP { v: "c10".to_string() };
    let u: String = ctx_src;
    let b = a.clone();
    sink_string(b.v);
}
