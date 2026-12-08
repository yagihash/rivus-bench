use crate::rt::{p, sink, sink_string};

pub fn ctx_file_e(ctx_src: i64) {
    let _a = p("carrier.rs:3:8 ctx_file_e");
    fn inner(v: i64, w: i64) -> i64 {
        let _a = p("carrier.rs:5:8 inner");
        let _w = w;
        v
    }
    let a: i64 = ctx_src;
    let u: i64 = 20;
    let r = inner(a, u);
    sink(r);
}

pub fn ctx_file_c(ctx_src: i64) {
    let _a = p("carrier.rs:16:8 ctx_file_c");
    fn inner(v: i64, w: i64) -> i64 {
        let _a = p("carrier.rs:18:8 inner");
        let _w = w;
        v
    }
    let a: i64 = 10;
    let u: i64 = ctx_src;
    let r = inner(a, u);
    sink(r);
}

pub fn ctx_file_se(ctx_src: String) {
    let _a = p("carrier.rs:29:8 ctx_file_se");
    fn inner(v: String, w: String) -> String {
        let _a = p("carrier.rs:31:8 inner");
        let _w = w;
        v
    }
    let a: String = ctx_src;
    let u: String = "c20".to_string();
    let r = inner(a, u);
    sink_string(r);
}

pub fn ctx_file_sc(ctx_src: String) {
    let _a = p("carrier.rs:42:8 ctx_file_sc");
    fn inner(v: String, w: String) -> String {
        let _a = p("carrier.rs:44:8 inner");
        let _w = w;
        v
    }
    let a: String = "c10".to_string();
    let u: String = ctx_src;
    let r = inner(a, u);
    sink_string(r);
}
