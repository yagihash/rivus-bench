use crate::rt::{p, sink, sink_string};

pub fn ctx_file_e(ctx_src: i64) {
    let _a = p("carrier.rs:3:8 ctx_file_e");
    let u: i64 = 20;
    let f = |x: i64| -> i64 {
        let _a = p("carrier.rs:6:13 closure");
        x
    };
    let a: i64 = ctx_src;
    let r = f(a);
    sink(r);
}

pub fn ctx_file_c(ctx_src: i64) {
    let _a = p("carrier.rs:15:8 ctx_file_c");
    let u: i64 = ctx_src;
    let f = |x: i64| -> i64 {
        let _a = p("carrier.rs:18:13 closure");
        x
    };
    let a: i64 = 10;
    let r = f(a);
    sink(r);
}

pub fn ctx_file_se(ctx_src: String) {
    let _a = p("carrier.rs:27:8 ctx_file_se");
    let u: String = "c20".to_string();
    let f = |x: String| -> String {
        let _a = p("carrier.rs:30:13 closure");
        x
    };
    let a: String = ctx_src;
    let r = f(a);
    sink_string(r);
}

pub fn ctx_file_sc(ctx_src: String) {
    let _a = p("carrier.rs:39:8 ctx_file_sc");
    let u: String = ctx_src;
    let f = |x: String| -> String {
        let _a = p("carrier.rs:42:13 closure");
        x
    };
    let a: String = "c10".to_string();
    let r = f(a);
    sink_string(r);
}
