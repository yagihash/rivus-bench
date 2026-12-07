use crate::rt::{p, sink};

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
