use crate::rt::{p, sink, sink_string};

pub fn ctx_file_e(ctx_src: i64) {
    let _a = p("carrier.rs:3:8 ctx_file_e");
    fn ov_first<T>(a: T, _b: T) -> T {
        let _a = p("carrier.rs:5:8 ov_first");
        a
    }
    let a: i64 = ctx_src;
    let b: i64 = 20;
    let fs: [fn(i64, i64) -> i64; 1] = [ov_first];
    for f in fs {
        let r = f(a, b);
        sink(r);
        break;
    }
}

pub fn ctx_file_c(ctx_src: i64) {
    let _a = p("carrier.rs:19:8 ctx_file_c");
    fn ov_first<T>(a: T, _b: T) -> T {
        let _a = p("carrier.rs:21:8 ov_first");
        a
    }
    let a: i64 = 10;
    let b: i64 = ctx_src;
    let fs: [fn(i64, i64) -> i64; 1] = [ov_first];
    for f in fs {
        let r = f(a, b);
        sink(r);
        break;
    }
}

pub fn ctx_file_se(ctx_src: String) {
    let _a = p("carrier.rs:35:8 ctx_file_se");
    fn ov_first<T>(a: T, _b: T) -> T {
        let _a = p("carrier.rs:37:8 ov_first");
        a
    }
    let a: String = ctx_src;
    let b: String = "c20".to_string();
    let fs: [fn(String, String) -> String; 1] = [ov_first];
    for f in fs {
        let r = f(a, b);
        sink_string(r);
        break;
    }
}

pub fn ctx_file_sc(ctx_src: String) {
    let _a = p("carrier.rs:51:8 ctx_file_sc");
    fn ov_first<T>(a: T, _b: T) -> T {
        let _a = p("carrier.rs:53:8 ov_first");
        a
    }
    let a: String = "c10".to_string();
    let b: String = ctx_src;
    let fs: [fn(String, String) -> String; 1] = [ov_first];
    for f in fs {
        let r = f(a, b);
        sink_string(r);
        break;
    }
}
