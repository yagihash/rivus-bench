use crate::rt::{p, sink, sink_string};

pub fn ctx_file_e(ctx_src: i64) {
    let _a = p("carrier.rs:3:8 ctx_file_e");
    #[cfg(any())]
    let v: i64 = 10;
    #[cfg(all())]
    let v: i64 = ctx_src;
    sink(v);
}

pub fn ctx_file_c(ctx_src: i64) {
    let _a = p("carrier.rs:12:8 ctx_file_c");
    #[cfg(any())]
    let v: i64 = ctx_src;
    #[cfg(all())]
    let v: i64 = 20;
    sink(v);
}

pub fn ctx_file_se(ctx_src: String) {
    let _a = p("carrier.rs:21:8 ctx_file_se");
    #[cfg(any())]
    let v: String = "c10".to_string();
    #[cfg(all())]
    let v: String = ctx_src;
    sink_string(v);
}

pub fn ctx_file_sc(ctx_src: String) {
    let _a = p("carrier.rs:30:8 ctx_file_sc");
    #[cfg(any())]
    let v: String = ctx_src;
    #[cfg(all())]
    let v: String = "c20".to_string();
    sink_string(v);
}
