use crate::rt::{p, d, sink, sink_string};

pub fn ctx_file_e(ctx_src: i64) {
    let _a = p("carrier.rs:3:8 ctx_file_e");
    let mut total: i64 = 20;
    let u: i64 = 30;
    let mut bump = |by: i64| {
        let _a = p("carrier.rs:7:20 closure");
        if crate::rt::d() {
            total = by;
        }
    };
    let a: i64 = ctx_src;
    bump(a);
    sink(total);
}

pub fn ctx_file_c(ctx_src: i64) {
    let _a = p("carrier.rs:18:8 ctx_file_c");
    let mut total: i64 = 20;
    let u: i64 = ctx_src;
    let mut bump = |by: i64| {
        let _a = p("carrier.rs:22:20 closure");
        if crate::rt::d() {
            total = by;
        }
    };
    let a: i64 = 10;
    bump(a);
    sink(total);
}

pub fn ctx_file_se(ctx_src: String) {
    let _a = p("carrier.rs:33:8 ctx_file_se");
    let mut total: String = "c20".to_string();
    let u: String = "c30".to_string();
    let mut bump = |by: String| {
        let _a = p("carrier.rs:37:20 closure");
        if crate::rt::d() {
            total = by;
        }
    };
    let a: String = ctx_src;
    bump(a);
    sink_string(total);
}

pub fn ctx_file_sc(ctx_src: String) {
    let _a = p("carrier.rs:48:8 ctx_file_sc");
    let mut total: String = "c20".to_string();
    let u: String = ctx_src;
    let mut bump = |by: String| {
        let _a = p("carrier.rs:52:20 closure");
        if crate::rt::d() {
            total = by;
        }
    };
    let a: String = "c10".to_string();
    bump(a);
    sink_string(total);
}
