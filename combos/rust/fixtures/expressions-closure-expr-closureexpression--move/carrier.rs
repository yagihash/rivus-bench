use crate::rt::{p, sink, sink_string};

pub fn ctx_file_e(ctx_src: i64) {
    let _a = p("carrier.rs:3:8 ctx_file_e");
    let mut x: i64 = ctx_src;
    let f = move || {
        let _a = p("carrier.rs:6:18 closure");
        x
    };
    x = 20;
    let w = x;
    let r = f();
    sink(r);
}

pub fn ctx_file_c(ctx_src: i64) {
    let _a = p("carrier.rs:16:8 ctx_file_c");
    let mut x: i64 = 10;
    let f = move || {
        let _a = p("carrier.rs:19:18 closure");
        x
    };
    x = ctx_src;
    let w = x;
    let r = f();
    sink(r);
}

pub fn ctx_file_se(ctx_src: String) {
    let _a = p("carrier.rs:29:8 ctx_file_se");
    let mut x: String = ctx_src;
    let f = move || {
        let _a = p("carrier.rs:32:18 closure");
        x
    };
    x = "c20".to_string();
    let w = x;
    let r = f();
    sink_string(r);
}

pub fn ctx_file_sc(ctx_src: String) {
    let _a = p("carrier.rs:42:8 ctx_file_sc");
    let mut x: String = "c10".to_string();
    let f = move || {
        let _a = p("carrier.rs:45:18 closure");
        x
    };
    x = ctx_src;
    let w = x;
    let r = f();
    sink_string(r);
}
