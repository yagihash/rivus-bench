use crate::rt::{p, d, sink};

pub fn ctx_file_e(ctx_src: i64) {
    let _a = p("carrier.rs:3:8 ctx_file_e");
    let b: i64 = 20;
    let mut o: Option<i64> = if d() {
        Some(b)
    } else {
        None
    };
    match o {
        Some(ref mut v) => {
            *v = ctx_src;
        }
        None => {}
    }
    let x: i64 = match o {
        Some(w) => w,
        None => 30,
    };
    sink(x);
}

pub fn ctx_file_c(ctx_src: i64) {
    let _a = p("carrier.rs:24:8 ctx_file_c");
    let b: i64 = ctx_src;
    let mut o: Option<i64> = if d() {
        Some(b)
    } else {
        None
    };
    match o {
        Some(ref mut v) => {
            *v = 10;
        }
        None => {}
    }
    let x: i64 = match o {
        Some(w) => w,
        None => 30,
    };
    sink(x);
}
