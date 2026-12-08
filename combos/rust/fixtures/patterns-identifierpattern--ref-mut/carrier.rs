use crate::rt::{p, d, sink, sink_string};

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

pub fn ctx_file_se(ctx_src: String) {
    let _a = p("carrier.rs:45:8 ctx_file_se");
    let b: String = "c20".to_string();
    let mut o: Option<String> = if d() {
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
    let x: String = match o {
        Some(w) => w,
        None => "c30".to_string(),
    };
    sink_string(x);
}

pub fn ctx_file_sc(ctx_src: String) {
    let _a = p("carrier.rs:66:8 ctx_file_sc");
    let b: String = ctx_src;
    let mut o: Option<String> = if d() {
        Some(b)
    } else {
        None
    };
    match o {
        Some(ref mut v) => {
            *v = "c10".to_string();
        }
        None => {}
    }
    let x: String = match o {
        Some(w) => w,
        None => "c30".to_string(),
    };
    sink_string(x);
}
