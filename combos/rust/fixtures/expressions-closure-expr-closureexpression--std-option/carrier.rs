use crate::rt::{p, d, sink, sink_string};

pub fn ctx_file_e(ctx_src: i64) {
    let _a = p("carrier.rs:3:8 ctx_file_e");
    let a: i64 = ctx_src;
    let u: i64 = 30;
    let o = if crate::rt::d() {
        Some(a)
    } else {
        None
    };
    let m = o.map(|x| {
        let _a = p("carrier.rs:12:19 closure");
        x
    });
    let r = m.unwrap_or_else(|| {
        let _a = p("carrier.rs:16:30 closure");
        20
    });
    sink(r);
}

pub fn ctx_file_c(ctx_src: i64) {
    let _a = p("carrier.rs:23:8 ctx_file_c");
    let a: i64 = 10;
    let u: i64 = ctx_src;
    let o = if crate::rt::d() {
        Some(a)
    } else {
        None
    };
    let m = o.map(|x| {
        let _a = p("carrier.rs:32:19 closure");
        x
    });
    let r = m.unwrap_or_else(|| {
        let _a = p("carrier.rs:36:30 closure");
        20
    });
    sink(r);
}

pub fn ctx_file_se(ctx_src: String) {
    let _a = p("carrier.rs:43:8 ctx_file_se");
    let a: String = ctx_src;
    let u: String = "c30".to_string();
    let o = if crate::rt::d() {
        Some(a)
    } else {
        None
    };
    let m = o.map(|x| {
        let _a = p("carrier.rs:52:19 closure");
        x
    });
    let r = m.unwrap_or_else(|| {
        let _a = p("carrier.rs:56:30 closure");
        "c20".to_string()
    });
    sink_string(r);
}

pub fn ctx_file_sc(ctx_src: String) {
    let _a = p("carrier.rs:63:8 ctx_file_sc");
    let a: String = "c10".to_string();
    let u: String = ctx_src;
    let o = if crate::rt::d() {
        Some(a)
    } else {
        None
    };
    let m = o.map(|x| {
        let _a = p("carrier.rs:72:19 closure");
        x
    });
    let r = m.unwrap_or_else(|| {
        let _a = p("carrier.rs:76:30 closure");
        "c20".to_string()
    });
    sink_string(r);
}
