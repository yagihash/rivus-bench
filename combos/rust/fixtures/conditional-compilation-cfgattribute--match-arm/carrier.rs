use crate::rt::{p, sink, sink_string};

pub fn ctx_file_e(ctx_src: i64) {
    let _a = p("carrier.rs:3:8 ctx_file_e");
    let n: i64 = 1;
    let r: i64 = match n {
        #[cfg(any())]
        1 => 10,
        #[cfg(all())]
        1 => ctx_src,
        _ => 0,
    };
    sink(r);
}

pub fn ctx_file_c(ctx_src: i64) {
    let _a = p("carrier.rs:16:8 ctx_file_c");
    let n: i64 = 1;
    let r: i64 = match n {
        #[cfg(any())]
        1 => ctx_src,
        #[cfg(all())]
        1 => 20,
        _ => 0,
    };
    sink(r);
}

pub fn ctx_file_se(ctx_src: String) {
    let _a = p("carrier.rs:29:8 ctx_file_se");
    let n: i64 = 1;
    let r: String = match n {
        #[cfg(any())]
        1 => "c10".to_string(),
        #[cfg(all())]
        1 => ctx_src,
        _ => String::new(),
    };
    sink_string(r);
}

pub fn ctx_file_sc(ctx_src: String) {
    let _a = p("carrier.rs:42:8 ctx_file_sc");
    let n: i64 = 1;
    let r: String = match n {
        #[cfg(any())]
        1 => ctx_src,
        #[cfg(all())]
        1 => "c20".to_string(),
        _ => String::new(),
    };
    sink_string(r);
}
