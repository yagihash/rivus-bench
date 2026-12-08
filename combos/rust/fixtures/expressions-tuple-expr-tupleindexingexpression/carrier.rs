use crate::rt::{p, d, sink, sink_string};

pub fn ctx_file_e(ctx_src: i64) {
    let _a = p("carrier.rs:3:8 ctx_file_e");
    let a: i64 = ctx_src;
    let b: i64 = 20;
    let c: i64 = 30;
    let mut t = (a, b);
    t.1 = c;
    sink(if crate::rt::d() { t.0 } else { t.1 });
}

pub fn ctx_file_c(ctx_src: i64) {
    let _a = p("carrier.rs:13:8 ctx_file_c");
    let a: i64 = 10;
    let b: i64 = ctx_src;
    let c: i64 = 30;
    let mut t = (a, b);
    t.1 = c;
    sink(if crate::rt::d() { t.0 } else { t.1 });
}

pub fn ctx_file_se(ctx_src: String) {
    let _a = p("carrier.rs:23:8 ctx_file_se");
    let a: String = ctx_src;
    let b: String = "c20".to_string();
    let c: String = "c30".to_string();
    let mut t = (a, b);
    t.1 = c;
    sink_string(if crate::rt::d() { t.0 } else { t.1 });
}

pub fn ctx_file_sc(ctx_src: String) {
    let _a = p("carrier.rs:33:8 ctx_file_sc");
    let a: String = "c10".to_string();
    let b: String = ctx_src;
    let c: String = "c30".to_string();
    let mut t = (a, b);
    t.1 = c;
    sink_string(if crate::rt::d() { t.0 } else { t.1 });
}
