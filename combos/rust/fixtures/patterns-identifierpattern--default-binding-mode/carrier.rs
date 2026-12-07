use crate::rt::{p, d, sink};

pub fn ctx_file_e(ctx_src: i64) {
    let _a = p("carrier.rs:3:8 ctx_file_e");
    let a: i64 = ctx_src;
    let mut o: Option<i64> = if d() {
        Some(a)
    } else {
        None
    };
    let r: i64 = match &o {
        Some(v) => {
            (*v).clone()
        }
        None => 0,
    };
    match &mut o {
        Some(v) => {
            *v = 20;
        }
        None => {}
    }
    let x: i64 = match o {
        Some(w) => w,
        None => 0,
    };
    let _u: i64 = 30;
    let z: i64 = r + &x;
    sink(z);
}

pub fn ctx_file_c(ctx_src: i64) {
    let _a = p("carrier.rs:32:8 ctx_file_c");
    let a: i64 = 10;
    let mut o: Option<i64> = if d() {
        Some(a)
    } else {
        None
    };
    let r: i64 = match &o {
        Some(v) => {
            (*v).clone()
        }
        None => 0,
    };
    match &mut o {
        Some(v) => {
            *v = 20;
        }
        None => {}
    }
    let x: i64 = match o {
        Some(w) => w,
        None => 0,
    };
    let _u: i64 = ctx_src;
    let z: i64 = r + &x;
    sink(z);
}
